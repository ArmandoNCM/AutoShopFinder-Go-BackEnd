package auth

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"google.golang.org/api/idtoken"
)

// GoogleProfile holds verified Google ID token fields used for app_user upsert.
type GoogleProfile struct {
	Sub             string
	Email           string
	EmailVerified   bool
	DisplayName     string
	HostedDomain    string // unused for now
	NormalizedEmail string // empty if no usable email
}

// VerifyGoogleIDToken validates a Google ID token against any of the configured OAuth client IDs (aud).
func VerifyGoogleIDToken(ctx context.Context, idToken string, audiences []string) (GoogleProfile, error) {
	if len(audiences) == 0 {
		return GoogleProfile{}, errors.New("google: no GOOGLE_OAUTH_CLIENT_IDS configured")
	}
	var lastErr error
	for _, aud := range audiences {
		payload, err := idtoken.Validate(ctx, idToken, aud)
		if err != nil {
			lastErr = err
			continue
		}
		iss, _ := payload.Claims["iss"].(string)
		if iss != "accounts.google.com" && iss != "https://accounts.google.com" {
			return GoogleProfile{}, fmt.Errorf("google: invalid iss %q", iss)
		}
		sub, _ := payload.Claims["sub"].(string)
		if sub == "" {
			return GoogleProfile{}, errors.New("google: missing sub")
		}
		email, _ := payload.Claims["email"].(string)
		ev := false
		switch v := payload.Claims["email_verified"].(type) {
		case bool:
			ev = v
		case string:
			ev = strings.EqualFold(v, "true")
		}
		name, _ := payload.Claims["name"].(string)
		if strings.TrimSpace(name) == "" {
			name = fallbackDisplayName(email, sub)
		}
		prof := GoogleProfile{
			Sub:           sub,
			Email:         email,
			EmailVerified: ev,
			DisplayName:   strings.TrimSpace(name),
		}
		if email != "" && ev {
			prof.NormalizedEmail = NormalizeEmail(email)
		}
		return prof, nil
	}
	if lastErr != nil {
		return GoogleProfile{}, lastErr
	}
	return GoogleProfile{}, errors.New("google: token validation failed")
}
