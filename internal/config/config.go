package config

import (
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"
)

type Config struct {
	Port           int
	MySQLHost      string
	MySQLPort      string
	MySQLUser      string
	MySQLPassword  string
	MySQLDatabase  string

	// App JWT (HS256) for AutoShopFinder API after IdP sign-in.
	JWTSecret     string
	JWTExpiration time.Duration

	// Google ID token audiences (comma-separated OAuth client IDs).
	GoogleOAuthClientIDs []string

	// Apple Sign in: Services ID or bundle ID used as identity token `aud`.
	AppleClientID string

	// Hook: raw bearer token -> tow_truck_driver.id (comma-separated token:id pairs).
	HookDriverBearers map[string]int64

	// LOG_PHONE_OTP=true logs generated OTP at INFO (local dev only).
	LogPhoneOTP bool
}

func Load() (Config, error) {
	cfg := Config{
		MySQLHost:     getenvDefault("MYSQL_HOST", "127.0.0.1"),
		MySQLPort:     getenvDefault("MYSQL_PORT", "3306"),
		MySQLUser:     getenvDefault("MYSQL_USER", "root"),
		MySQLPassword: os.Getenv("MYSQL_PASSWORD"),
		MySQLDatabase: getenvDefault("MYSQL_DATABASE", "auto_shop_finder"),
		JWTSecret:     os.Getenv("JWT_SECRET"),
		AppleClientID: strings.TrimSpace(os.Getenv("APPLE_CLIENT_ID")),
	}
	if s := strings.TrimSpace(os.Getenv("GOOGLE_OAUTH_CLIENT_IDS")); s != "" {
		for _, part := range strings.Split(s, ",") {
			part = strings.TrimSpace(part)
			if part != "" {
				cfg.GoogleOAuthClientIDs = append(cfg.GoogleOAuthClientIDs, part)
			}
		}
	}
	cfg.JWTExpiration = 24 * time.Hour
	if v := strings.TrimSpace(os.Getenv("JWT_EXPIRATION_SECONDS")); v != "" {
		sec, err := strconv.Atoi(v)
		if err != nil {
			return Config{}, fmt.Errorf("JWT_EXPIRATION_SECONDS: %w", err)
		}
		if sec <= 0 {
			return Config{}, fmt.Errorf("JWT_EXPIRATION_SECONDS must be positive")
		}
		cfg.JWTExpiration = time.Duration(sec) * time.Second
	}

	var err error
	cfg.HookDriverBearers, err = parseHookDriverBearers(os.Getenv("HOOK_DRIVER_BEARERS"))
	if err != nil {
		return Config{}, err
	}

	cfg.LogPhoneOTP = strings.EqualFold(strings.TrimSpace(os.Getenv("LOG_PHONE_OTP")), "true")

	portStr := os.Getenv("PORT")
	if portStr == "" {
		cfg.Port = 3000
	} else {
		p, err := strconv.Atoi(portStr)
		if err != nil {
			return Config{}, fmt.Errorf("PORT: %w", err)
		}
		cfg.Port = p
	}
	return cfg, nil
}

func parseHookDriverBearers(raw string) (map[string]int64, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return map[string]int64{}, nil
	}
	out := make(map[string]int64)
	for _, pair := range strings.Split(raw, ",") {
		pair = strings.TrimSpace(pair)
		if pair == "" {
			continue
		}
		idx := strings.LastIndex(pair, ":")
		if idx <= 0 || idx == len(pair)-1 {
			return nil, fmt.Errorf("HOOK_DRIVER_BEARERS: invalid pair %q (want token:driverId)", pair)
		}
		token := strings.TrimSpace(pair[:idx])
		idStr := strings.TrimSpace(pair[idx+1:])
		if token == "" {
			return nil, fmt.Errorf("HOOK_DRIVER_BEARERS: empty token in %q", pair)
		}
		id, err := strconv.ParseInt(idStr, 10, 64)
		if err != nil || id <= 0 {
			return nil, fmt.Errorf("HOOK_DRIVER_BEARERS: invalid driver id in %q", pair)
		}
		if _, dup := out[token]; dup {
			return nil, fmt.Errorf("HOOK_DRIVER_BEARERS: duplicate token")
		}
		out[token] = id
	}
	return out, nil
}

func getenvDefault(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}
