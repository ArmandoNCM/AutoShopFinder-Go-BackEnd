package service

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"time"

	"autoshopfinder/golandbackend/internal/auth"
	"autoshopfinder/golandbackend/internal/config"
	"autoshopfinder/golandbackend/internal/domain"
	"autoshopfinder/golandbackend/internal/repository"
)

type AuthService struct {
	db      *sql.DB
	users   repository.UserRepository
	cfg     config.Config
	jwtTTL  time.Duration
	jwtSecret []byte
}

func NewAuthService(db *sql.DB, users repository.UserRepository, cfg config.Config) *AuthService {
	return &AuthService{
		db:        db,
		users:     users,
		cfg:       cfg,
		jwtTTL:    cfg.JWTExpiration,
		jwtSecret: []byte(cfg.JWTSecret),
	}
}

type SignInInput struct {
	Provider string // "google" | "apple"
	IDToken  string
}

func (s *AuthService) SignIn(ctx context.Context, in SignInInput) (domain.SignInResponse, error) {
	var out domain.SignInResponse
	if len(s.jwtSecret) == 0 {
		return out, fmt.Errorf("JWT_SECRET is required")
	}
	in.Provider = strings.ToLower(strings.TrimSpace(in.Provider))
	in.IDToken = strings.TrimSpace(in.IDToken)
	if in.IDToken == "" {
		return out, fmt.Errorf("%w: missing id_token", repository.ErrValidation)
	}
	switch in.Provider {
	case "google":
		return s.signInGoogle(ctx, in.IDToken)
	case "apple":
		return s.signInApple(ctx, in.IDToken)
	default:
		return out, fmt.Errorf("%w: invalid provider", repository.ErrValidation)
	}
}

func (s *AuthService) signInRetryLookup(ctx context.Context, provider, googleSub, appleSub string) (domain.SignInResponse, error) {
	var u *repository.AppUserRow
	var err error
	if provider == "google" {
		u, err = s.users.FindByGoogleSub(ctx, s.db, googleSub)
	} else {
		u, err = s.users.FindByAppleSub(ctx, s.db, appleSub)
	}
	if err != nil {
		return domain.SignInResponse{}, err
	}
	if u == nil {
		return domain.SignInResponse{}, repository.ErrConflict
	}
	return s.issueForUser(ctx, u.ID)
}

func (s *AuthService) signInGoogle(ctx context.Context, idToken string) (domain.SignInResponse, error) {
	prof, err := auth.VerifyGoogleIDToken(ctx, idToken, s.cfg.GoogleOAuthClientIDs)
	if err != nil {
		return domain.SignInResponse{}, err
	}
	tx, err := s.db.BeginTx(ctx, &sql.TxOptions{Isolation: sql.LevelReadCommitted})
	if err != nil {
		return domain.SignInResponse{}, err
	}
	defer func() { _ = tx.Rollback() }()

	u, err := s.users.FindByGoogleSub(ctx, tx, prof.Sub)
	if err != nil {
		return domain.SignInResponse{}, err
	}
	if u != nil {
		if err := tx.Commit(); err != nil {
			return domain.SignInResponse{}, err
		}
		return s.issueForUser(ctx, u.ID)
	}
	if prof.NormalizedEmail != "" {
		byEmail, err := s.users.FindByEmail(ctx, tx, prof.NormalizedEmail)
		if err != nil {
			return domain.SignInResponse{}, err
		}
		if byEmail != nil {
			if err := s.users.LinkGoogleToUser(ctx, tx, byEmail.ID, prof.Sub); err != nil {
				return domain.SignInResponse{}, err
			}
			if prof.Email != "" && !byEmail.Email.Valid {
				_ = s.users.SetEmailIfNull(ctx, tx, byEmail.ID, prof.NormalizedEmail)
			}
			if err := tx.Commit(); err != nil {
				return domain.SignInResponse{}, err
			}
			return s.issueForUser(ctx, byEmail.ID)
		}
	}
	email := sql.NullString{Valid: false}
	if prof.NormalizedEmail != "" {
		email = sql.NullString{String: prof.NormalizedEmail, Valid: true}
	}
	id, err := s.users.Insert(ctx, tx,
		sql.NullString{String: prof.Sub, Valid: true},
		sql.NullString{Valid: false},
		email,
		prof.DisplayName,
	)
	if err != nil {
		if errors.Is(err, repository.ErrConflict) {
			_ = tx.Rollback()
			return s.signInRetryLookup(ctx, "google", prof.Sub, "")
		}
		return domain.SignInResponse{}, err
	}
	if err := tx.Commit(); err != nil {
		return domain.SignInResponse{}, err
	}
	return s.issueForUser(ctx, id)
}

func (s *AuthService) signInApple(ctx context.Context, idToken string) (domain.SignInResponse, error) {
	prof, err := auth.VerifyAppleIdentityToken(ctx, idToken, s.cfg.AppleClientID)
	if err != nil {
		return domain.SignInResponse{}, err
	}
	tx, err := s.db.BeginTx(ctx, &sql.TxOptions{Isolation: sql.LevelReadCommitted})
	if err != nil {
		return domain.SignInResponse{}, err
	}
	defer func() { _ = tx.Rollback() }()

	u, err := s.users.FindByAppleSub(ctx, tx, prof.Sub)
	if err != nil {
		return domain.SignInResponse{}, err
	}
	if u != nil {
		if err := tx.Commit(); err != nil {
			return domain.SignInResponse{}, err
		}
		return s.issueForUser(ctx, u.ID)
	}
	if prof.NormalizedEmail != "" {
		byEmail, err := s.users.FindByEmail(ctx, tx, prof.NormalizedEmail)
		if err != nil {
			return domain.SignInResponse{}, err
		}
		if byEmail != nil {
			if err := s.users.LinkAppleToUser(ctx, tx, byEmail.ID, prof.Sub); err != nil {
				return domain.SignInResponse{}, err
			}
			if prof.Email != "" && !byEmail.Email.Valid {
				_ = s.users.SetEmailIfNull(ctx, tx, byEmail.ID, prof.NormalizedEmail)
			}
			if err := tx.Commit(); err != nil {
				return domain.SignInResponse{}, err
			}
			return s.issueForUser(ctx, byEmail.ID)
		}
	}
	email := sql.NullString{Valid: false}
	if prof.NormalizedEmail != "" {
		email = sql.NullString{String: prof.NormalizedEmail, Valid: true}
	}
	id, err := s.users.Insert(ctx, tx,
		sql.NullString{Valid: false},
		sql.NullString{String: prof.Sub, Valid: true},
		email,
		prof.DisplayName,
	)
	if err != nil {
		if errors.Is(err, repository.ErrConflict) {
			_ = tx.Rollback()
			return s.signInRetryLookup(ctx, "apple", "", prof.Sub)
		}
		return domain.SignInResponse{}, err
	}
	if err := tx.Commit(); err != nil {
		return domain.SignInResponse{}, err
	}
	return s.issueForUser(ctx, id)
}

func (s *AuthService) issueForUser(ctx context.Context, userID int64) (domain.SignInResponse, error) {
	tok, exp, err := auth.IssueUserToken(s.jwtSecret, userID, s.jwtTTL)
	if err != nil {
		return domain.SignInResponse{}, err
	}
	row, err := s.users.GetByID(ctx, s.db, userID)
	if err != nil {
		return domain.SignInResponse{}, err
	}
	if row == nil {
		return domain.SignInResponse{}, repository.ErrNotFound
	}
	u := mapUserRow(row)
	return domain.SignInResponse{
		AccessToken: tok,
		TokenType:   "Bearer",
		ExpiresIn:   int64(time.Until(exp).Seconds()),
		ExpiresAt:   exp,
		User:        u,
	}, nil
}

func mapUserRow(row *repository.AppUserRow) domain.AppUser {
	u := domain.AppUser{
		ID:          row.ID,
		DisplayName: row.DisplayName,
		HasGoogle:   row.GoogleSub.Valid,
		HasApple:    row.AppleSub.Valid,
		CreatedAt:   row.CreatedAt,
		UpdatedAt:   row.UpdatedAt,
	}
	if row.Email.Valid {
		s := row.Email.String
		u.Email = &s
	}
	if row.PhoneE164.Valid {
		s := row.PhoneE164.String
		u.PhoneE164 = &s
	}
	if row.PhoneVerifiedAt.Valid {
		t := row.PhoneVerifiedAt.Time
		u.PhoneVerifiedAt = &t
	}
	return u
}
