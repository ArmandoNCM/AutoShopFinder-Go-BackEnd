package auth

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

type contextKey int

const ctxKeyUserID contextKey = 1

const ctxKeyDriverID contextKey = 2

func IssueUserToken(secret []byte, userID int64, ttl time.Duration) (string, time.Time, error) {
	if len(secret) == 0 {
		return "", time.Time{}, errors.New("jwt: empty secret")
	}
	now := time.Now().UTC()
	exp := now.Add(ttl)
	t := jwt.NewWithClaims(jwt.SigningMethodHS256, userJWTClaims{
		UserID: userID,
		Typ:    "user",
		RegisteredClaims: jwt.RegisteredClaims{
			Subject:   fmt.Sprintf("%d", userID),
			IssuedAt:  jwt.NewNumericDate(now),
			ExpiresAt: jwt.NewNumericDate(exp),
		},
	})
	s, err := t.SignedString(secret)
	if err != nil {
		return "", time.Time{}, err
	}
	return s, exp, nil
}

type userJWTClaims struct {
	UserID int64  `json:"uid"`
	Typ    string `json:"typ"`
	jwt.RegisteredClaims
}

func ParseUserToken(secret []byte, tokenString string) (int64, error) {
	if len(secret) == 0 {
		return 0, errors.New("jwt: empty secret")
	}
	var c userJWTClaims
	_, err := jwt.ParseWithClaims(tokenString, &c, func(t *jwt.Token) (any, error) {
		if t.Method != jwt.SigningMethodHS256 {
			return nil, fmt.Errorf("unexpected signing method: %v", t.Header["alg"])
		}
		return secret, nil
	})
	if err != nil {
		return 0, err
	}
	if c.Typ != "" && c.Typ != "user" {
		return 0, errors.New("jwt: wrong token type")
	}
	if c.UserID <= 0 && c.Subject != "" {
		var id int64
		if n, _ := fmt.Sscanf(c.Subject, "%d", &id); n == 1 && id > 0 {
			c.UserID = id
		}
	}
	if c.UserID <= 0 {
		return 0, errors.New("jwt: missing user id")
	}
	return c.UserID, nil
}

func ContextWithUserID(ctx context.Context, userID int64) context.Context {
	return context.WithValue(ctx, ctxKeyUserID, userID)
}

func UserIDFromContext(ctx context.Context) (int64, bool) {
	v := ctx.Value(ctxKeyUserID)
	if v == nil {
		return 0, false
	}
	id, ok := v.(int64)
	return id, ok
}

func ContextWithDriverID(ctx context.Context, driverID int64) context.Context {
	return context.WithValue(ctx, ctxKeyDriverID, driverID)
}

func DriverIDFromContext(ctx context.Context) (int64, bool) {
	v := ctx.Value(ctxKeyDriverID)
	if v == nil {
		return 0, false
	}
	id, ok := v.(int64)
	return id, ok
}
