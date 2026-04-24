package domain

import "time"

type AppUser struct {
	ID               int64      `json:"id"`
	DisplayName      string     `json:"display_name"`
	Email            *string    `json:"email,omitempty"`
	PhoneE164        *string    `json:"phone_e164,omitempty"`
	PhoneVerifiedAt  *time.Time `json:"phone_verified_at,omitempty"`
	HasGoogle        bool       `json:"has_google"`
	HasApple         bool       `json:"has_apple"`
	CreatedAt        time.Time  `json:"created_at"`
	UpdatedAt        time.Time  `json:"updated_at"`
}

type SignInResponse struct {
	AccessToken string    `json:"access_token"`
	TokenType   string    `json:"token_type"`
	ExpiresIn   int64     `json:"expires_in"`
	User        AppUser   `json:"user"`
	ExpiresAt   time.Time `json:"expires_at"`
}

type PatchUserRequest struct {
	DisplayName *string `json:"display_name"`
	PhoneE164   *string `json:"phone_e164"`
}

type PhoneChallengeStartResponse struct {
	ChallengeID int64     `json:"challenge_id"`
	ExpiresAt   time.Time `json:"expires_at"`
}

type PhoneChallengeVerifyRequest struct {
	ChallengeID int64  `json:"challenge_id"`
	Code        string `json:"code"`
}
