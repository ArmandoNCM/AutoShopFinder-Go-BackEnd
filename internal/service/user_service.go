package service

import (
	"context"
	"crypto/rand"
	"database/sql"
	"fmt"
	"log"
	"math/big"
	"strings"
	"time"

	"autoshopfinder/golandbackend/internal/config"
	"autoshopfinder/golandbackend/internal/domain"
	"autoshopfinder/golandbackend/internal/phone"
	"autoshopfinder/golandbackend/internal/repository"
	"golang.org/x/crypto/bcrypt"
)

type UserService struct {
	db     *sql.DB
	users  repository.UserRepository
	cfg    config.Config
}

func NewUserService(db *sql.DB, users repository.UserRepository, cfg config.Config) *UserService {
	return &UserService{db: db, users: users, cfg: cfg}
}

func (s *UserService) Me(ctx context.Context, userID int64) (domain.AppUser, error) {
	row, err := s.users.GetByID(ctx, s.db, userID)
	if err != nil {
		return domain.AppUser{}, err
	}
	if row == nil {
		return domain.AppUser{}, repository.ErrNotFound
	}
	return mapUserRow(row), nil
}

func (s *UserService) PatchMe(ctx context.Context, userID int64, req domain.PatchUserRequest) (domain.AppUser, error) {
	var dn, ph *string
	if req.DisplayName != nil {
		t := strings.TrimSpace(*req.DisplayName)
		if t == "" {
			return domain.AppUser{}, fmt.Errorf("%w: display_name empty", repository.ErrValidation)
		}
		dn = &t
	}
	if req.PhoneE164 != nil {
		norm, err := phone.NormalizeE164(*req.PhoneE164)
		if err != nil {
			return domain.AppUser{}, fmt.Errorf("%w: phone_e164", repository.ErrValidation)
		}
		ph = &norm
	}
	if dn == nil && ph == nil {
		return s.Me(ctx, userID)
	}
	if err := s.users.UpdateProfile(ctx, s.db, userID, dn, ph); err != nil {
		return domain.AppUser{}, err
	}
	return s.Me(ctx, userID)
}

func (s *UserService) StartPhoneChallenge(ctx context.Context, userID int64, phoneE164 string) (domain.PhoneChallengeStartResponse, error) {
	var out domain.PhoneChallengeStartResponse
	norm, err := phone.NormalizeE164(phoneE164)
	if err != nil {
		return out, fmt.Errorf("%w: phone_e164", repository.ErrValidation)
	}
	otp, err := randomDigits(6)
	if err != nil {
		return out, err
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(otp), bcrypt.DefaultCost)
	if err != nil {
		return out, err
	}
	exp := time.Now().UTC().Add(10 * time.Minute)
	id, err := s.users.InsertPhoneChallenge(ctx, s.db, userID, norm, hash, exp)
	if err != nil {
		return out, err
	}
	if s.cfg.LogPhoneOTP {
		log.Printf("phone OTP (dev) user=%d challenge=%d code=%s", userID, id, otp)
	}
	return domain.PhoneChallengeStartResponse{ChallengeID: id, ExpiresAt: exp}, nil
}

func (s *UserService) VerifyPhoneChallenge(ctx context.Context, userID int64, req domain.PhoneChallengeVerifyRequest) error {
	req.Code = strings.TrimSpace(req.Code)
	if req.ChallengeID <= 0 || req.Code == "" {
		return fmt.Errorf("%w: challenge_id and code required", repository.ErrValidation)
	}
	ph, hash, exp, consumed, err := s.users.GetActivePhoneChallenge(ctx, s.db, userID, req.ChallengeID)
	if err != nil {
		return err
	}
	if consumed.Valid {
		return repository.ErrConflict
	}
	if time.Now().UTC().After(exp) {
		return fmt.Errorf("%w: challenge expired", repository.ErrValidation)
	}
	if err := bcrypt.CompareHashAndPassword(hash, []byte(req.Code)); err != nil {
		return fmt.Errorf("%w: invalid code", repository.ErrValidation)
	}
	now := time.Now().UTC()
	if err := s.users.MarkChallengeConsumed(ctx, s.db, req.ChallengeID, now); err != nil {
		return err
	}
	return s.users.SetPhoneVerified(ctx, s.db, userID, ph, now)
}

func randomDigits(n int) (string, error) {
	const digits = "0123456789"
	var b strings.Builder
	for i := 0; i < n; i++ {
		v, err := rand.Int(rand.Reader, big.NewInt(int64(len(digits))))
		if err != nil {
			return "", err
		}
		b.WriteByte(digits[v.Int64()])
	}
	return b.String(), nil
}
