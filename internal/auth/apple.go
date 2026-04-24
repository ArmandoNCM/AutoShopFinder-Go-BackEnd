package auth

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/MicahParks/keyfunc/v3"
	"github.com/golang-jwt/jwt/v5"
)

// AppleProfile holds verified Apple identity token fields.
type AppleProfile struct {
	Sub             string
	Email           string
	EmailVerified   bool
	DisplayName     string
	NormalizedEmail string
}

// VerifyAppleIdentityToken validates an Apple identity token (JWT) using Apple's JWKS.
func VerifyAppleIdentityToken(ctx context.Context, identityToken, clientID string) (AppleProfile, error) {
	clientID = strings.TrimSpace(clientID)
	if clientID == "" {
		return AppleProfile{}, errors.New("apple: missing APPLE_CLIENT_ID")
	}
	jwks, err := keyfunc.NewDefaultCtx(ctx, []string{"https://appleid.apple.com/auth/keys"})
	if err != nil {
		return AppleProfile{}, err
	}
	parser := jwt.NewParser(jwt.WithValidMethods([]string{"RS256"}), jwt.WithLeeway(10*time.Second))
	token, err := parser.Parse(identityToken, jwks.Keyfunc)
	if err != nil {
		return AppleProfile{}, err
	}
	claims, ok := token.Claims.(jwt.MapClaims)
	if !ok {
		return AppleProfile{}, errors.New("apple: invalid claims")
	}
	iss, _ := claims["iss"].(string)
	if iss != "https://appleid.apple.com" {
		return AppleProfile{}, fmt.Errorf("apple: invalid iss %q", iss)
	}
	sub, _ := claims["sub"].(string)
	if sub == "" {
		return AppleProfile{}, errors.New("apple: missing sub")
	}
	if !audienceContains(claims["aud"], clientID) {
		return AppleProfile{}, errors.New("apple: invalid aud")
	}
	email, _ := claims["email"].(string)
	email = strings.TrimSpace(email)
	ev := false
	switch v := claims["email_verified"].(type) {
	case bool:
		ev = v
	case string:
		ev = strings.EqualFold(v, "true")
	}
	name, _ := claims["name"].(string)
	name = strings.TrimSpace(name)
	if name == "" {
		name = fallbackDisplayName(email, sub)
	}
	prof := AppleProfile{
		Sub:           sub,
		Email:         email,
		EmailVerified: ev,
		DisplayName:   name,
	}
	if email != "" && ev {
		prof.NormalizedEmail = NormalizeEmail(email)
	}
	return prof, nil
}

func audienceContains(audClaim any, want string) bool {
	switch v := audClaim.(type) {
	case string:
		return v == want
	case []any:
		for _, x := range v {
			if s, ok := x.(string); ok && s == want {
				return true
			}
		}
	case []string:
		for _, s := range v {
			if s == want {
				return true
			}
		}
	}
	return false
}
