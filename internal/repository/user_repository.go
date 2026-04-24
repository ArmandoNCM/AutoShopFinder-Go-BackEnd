package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"github.com/go-sql-driver/mysql"
)

type AppUserRow struct {
	ID              int64
	GoogleSub       sql.NullString
	AppleSub        sql.NullString
	Email           sql.NullString
	DisplayName     string
	PhoneE164       sql.NullString
	PhoneVerifiedAt sql.NullTime
	CreatedAt       time.Time
	UpdatedAt       time.Time
}

type UserRepository interface {
	FindByGoogleSub(ctx context.Context, db DBTX, sub string) (*AppUserRow, error)
	FindByAppleSub(ctx context.Context, db DBTX, sub string) (*AppUserRow, error)
	FindByEmail(ctx context.Context, db DBTX, normalizedEmail string) (*AppUserRow, error)
	Insert(ctx context.Context, db DBTX, googleSub, appleSub sql.NullString, email sql.NullString, displayName string) (int64, error)
	// LinkGoogleToUser sets google_sub only if currently NULL or already the same sub (idempotent).
	LinkGoogleToUser(ctx context.Context, db DBTX, userID int64, googleSub string) error
	// LinkAppleToUser sets apple_sub only if currently NULL or already the same sub.
	LinkAppleToUser(ctx context.Context, db DBTX, userID int64, appleSub string) error
	GetByID(ctx context.Context, db DBTX, id int64) (*AppUserRow, error)
	UpdateProfile(ctx context.Context, db DBTX, id int64, displayName *string, phoneE164 *string) error
	SetPhoneVerified(ctx context.Context, db DBTX, id int64, phoneE164 string, at time.Time) error
	InsertPhoneChallenge(ctx context.Context, db DBTX, userID int64, phoneE164 string, otpHash []byte, expiresAt time.Time) (int64, error)
	GetActivePhoneChallenge(ctx context.Context, db DBTX, userID, challengeID int64) (phoneE164 string, otpHash []byte, expiresAt time.Time, consumedAt sql.NullTime, err error)
	MarkChallengeConsumed(ctx context.Context, db DBTX, challengeID int64, at time.Time) error
	SetEmailIfNull(ctx context.Context, db DBTX, id int64, email string) error
	UpdateEmail(ctx context.Context, db DBTX, id int64, email sql.NullString) error
}

type mysqlUserRepository struct{}

func NewUserRepository() UserRepository {
	return &mysqlUserRepository{}
}

func (r *mysqlUserRepository) FindByGoogleSub(ctx context.Context, db DBTX, sub string) (*AppUserRow, error) {
	return r.scanOne(ctx, db.QueryRowContext(ctx,
		`SELECT id, google_sub, apple_sub, email, display_name, phone_e164, phone_verified_at, created_at, updated_at
		 FROM app_user WHERE google_sub = ? LIMIT 1`, sub))
}

func (r *mysqlUserRepository) FindByAppleSub(ctx context.Context, db DBTX, sub string) (*AppUserRow, error) {
	return r.scanOne(ctx, db.QueryRowContext(ctx,
		`SELECT id, google_sub, apple_sub, email, display_name, phone_e164, phone_verified_at, created_at, updated_at
		 FROM app_user WHERE apple_sub = ? LIMIT 1`, sub))
}

func (r *mysqlUserRepository) FindByEmail(ctx context.Context, db DBTX, normalizedEmail string) (*AppUserRow, error) {
	return r.scanOne(ctx, db.QueryRowContext(ctx,
		`SELECT id, google_sub, apple_sub, email, display_name, phone_e164, phone_verified_at, created_at, updated_at
		 FROM app_user WHERE email = ? LIMIT 1`, normalizedEmail))
}

func (r *mysqlUserRepository) scanOne(ctx context.Context, row *sql.Row) (*AppUserRow, error) {
	var u AppUserRow
	err := row.Scan(
		&u.ID, &u.GoogleSub, &u.AppleSub, &u.Email, &u.DisplayName,
		&u.PhoneE164, &u.PhoneVerifiedAt, &u.CreatedAt, &u.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}
	return &u, nil
}

func (r *mysqlUserRepository) Insert(ctx context.Context, db DBTX, googleSub, appleSub sql.NullString, email sql.NullString, displayName string) (int64, error) {
	res, err := db.ExecContext(ctx,
		`INSERT INTO app_user (google_sub, apple_sub, email, display_name, phone_e164, phone_verified_at)
		 VALUES (?, ?, ?, ?, NULL, NULL)`,
		googleSub, appleSub, email, displayName,
	)
	if err != nil {
		var me *mysql.MySQLError
		if errors.As(err, &me) && me.Number == 1062 {
			return 0, ErrConflict
		}
		return 0, err
	}
	id, err := res.LastInsertId()
	if err != nil {
		return 0, err
	}
	return id, nil
}

func (r *mysqlUserRepository) LinkGoogleToUser(ctx context.Context, db DBTX, userID int64, googleSub string) error {
	res, err := db.ExecContext(ctx,
		`UPDATE app_user SET google_sub = ? WHERE id = ? AND (google_sub IS NULL OR google_sub = ?)`,
		googleSub, userID, googleSub,
	)
	if err != nil {
		var me *mysql.MySQLError
		if errors.As(err, &me) && me.Number == 1062 {
			return ErrConflict
		}
		return err
	}
	n, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if n == 0 {
		return ErrConflict
	}
	return nil
}

func (r *mysqlUserRepository) LinkAppleToUser(ctx context.Context, db DBTX, userID int64, appleSub string) error {
	res, err := db.ExecContext(ctx,
		`UPDATE app_user SET apple_sub = ? WHERE id = ? AND (apple_sub IS NULL OR apple_sub = ?)`,
		appleSub, userID, appleSub,
	)
	if err != nil {
		var me *mysql.MySQLError
		if errors.As(err, &me) && me.Number == 1062 {
			return ErrConflict
		}
		return err
	}
	n, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if n == 0 {
		return ErrConflict
	}
	return nil
}

func (r *mysqlUserRepository) GetByID(ctx context.Context, db DBTX, id int64) (*AppUserRow, error) {
	return r.scanOne(ctx, db.QueryRowContext(ctx,
		`SELECT id, google_sub, apple_sub, email, display_name, phone_e164, phone_verified_at, created_at, updated_at
		 FROM app_user WHERE id = ?`, id))
}

func (r *mysqlUserRepository) UpdateProfile(ctx context.Context, db DBTX, id int64, displayName *string, phoneE164 *string) error {
	if displayName == nil && phoneE164 == nil {
		return nil
	}
	if displayName != nil && phoneE164 != nil {
		_, err := db.ExecContext(ctx,
			`UPDATE app_user SET display_name = ?, phone_e164 = ? WHERE id = ?`,
			*displayName, *phoneE164, id)
		return err
	}
	if displayName != nil {
		_, err := db.ExecContext(ctx, `UPDATE app_user SET display_name = ? WHERE id = ?`, *displayName, id)
		return err
	}
	_, err := db.ExecContext(ctx, `UPDATE app_user SET phone_e164 = ? WHERE id = ?`, *phoneE164, id)
	return err
}

func (r *mysqlUserRepository) SetPhoneVerified(ctx context.Context, db DBTX, id int64, phoneE164 string, at time.Time) error {
	_, err := db.ExecContext(ctx,
		`UPDATE app_user SET phone_e164 = ?, phone_verified_at = ? WHERE id = ?`,
		phoneE164, at, id)
	return err
}

func (r *mysqlUserRepository) InsertPhoneChallenge(ctx context.Context, db DBTX, userID int64, phoneE164 string, otpHash []byte, expiresAt time.Time) (int64, error) {
	res, err := db.ExecContext(ctx,
		`INSERT INTO phone_verification_challenge (user_id, phone_e164, otp_code_hash, expires_at) VALUES (?, ?, ?, ?)`,
		userID, phoneE164, otpHash, expiresAt,
	)
	if err != nil {
		return 0, err
	}
	id, err := res.LastInsertId()
	return id, err
}

func (r *mysqlUserRepository) GetActivePhoneChallenge(ctx context.Context, db DBTX, userID, challengeID int64) (string, []byte, time.Time, sql.NullTime, error) {
	row := db.QueryRowContext(ctx,
		`SELECT phone_e164, otp_code_hash, expires_at, consumed_at
		 FROM phone_verification_challenge WHERE id = ? AND user_id = ? LIMIT 1`,
		challengeID, userID,
	)
	var phone string
	var hash []byte
	var exp time.Time
	var consumed sql.NullTime
	if err := row.Scan(&phone, &hash, &exp, &consumed); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return "", nil, time.Time{}, consumed, ErrNotFound
		}
		return "", nil, time.Time{}, consumed, err
	}
	return phone, hash, exp, consumed, nil
}

func (r *mysqlUserRepository) MarkChallengeConsumed(ctx context.Context, db DBTX, challengeID int64, at time.Time) error {
	res, err := db.ExecContext(ctx,
		`UPDATE phone_verification_challenge SET consumed_at = ? WHERE id = ? AND consumed_at IS NULL`,
		at, challengeID,
	)
	if err != nil {
		return err
	}
	n, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if n == 0 {
		return fmt.Errorf("challenge already consumed: %w", ErrConflict)
	}
	return nil
}

func (r *mysqlUserRepository) SetEmailIfNull(ctx context.Context, db DBTX, id int64, email string) error {
	_, err := db.ExecContext(ctx,
		`UPDATE app_user SET email = ? WHERE id = ? AND email IS NULL`, email, id)
	return err
}

func (r *mysqlUserRepository) UpdateEmail(ctx context.Context, db DBTX, id int64, email sql.NullString) error {
	_, err := db.ExecContext(ctx, `UPDATE app_user SET email = ? WHERE id = ?`, email, id)
	if err != nil {
		var me *mysql.MySQLError
		if errors.As(err, &me) && me.Number == 1062 {
			return ErrConflict
		}
		return err
	}
	return nil
}
