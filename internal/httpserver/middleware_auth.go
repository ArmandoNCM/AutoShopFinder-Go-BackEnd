package httpserver

import (
	"net/http"
	"strings"

	"autoshopfinder/golandbackend/internal/auth"
)

// UserBearer validates JWT and sets auth.UserIDFromContext.
func UserBearer(secret []byte) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			id, ok := parseBearerUser(r, secret)
			if !ok {
				w.Header().Set("Content-Type", "application/json")
				http.Error(w, `{"error":"Unauthorized"}`, http.StatusUnauthorized)
				return
			}
			ctx := auth.ContextWithUserID(r.Context(), id)
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

func parseBearerUser(r *http.Request, secret []byte) (int64, bool) {
	raw := strings.TrimSpace(r.Header.Get("Authorization"))
	parts := strings.SplitN(raw, " ", 2)
	if len(parts) != 2 || !strings.EqualFold(parts[0], "Bearer") {
		return 0, false
	}
	tok := strings.TrimSpace(parts[1])
	if tok == "" || len(secret) == 0 {
		return 0, false
	}
	id, err := auth.ParseUserToken(secret, tok)
	if err != nil {
		return 0, false
	}
	return id, true
}

// DriverBearer maps raw bearer token to driver id (from HOOK_DRIVER_BEARERS).
func DriverBearer(bearers map[string]int64) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			raw := strings.TrimSpace(r.Header.Get("Authorization"))
			parts := strings.SplitN(raw, " ", 2)
			if len(parts) != 2 || !strings.EqualFold(parts[0], "Bearer") {
				w.Header().Set("Content-Type", "application/json")
				http.Error(w, `{"error":"Unauthorized"}`, http.StatusUnauthorized)
				return
			}
			tok := strings.TrimSpace(parts[1])
			if tok == "" {
				w.Header().Set("Content-Type", "application/json")
				http.Error(w, `{"error":"Unauthorized"}`, http.StatusUnauthorized)
				return
			}
			id, ok := bearers[tok]
			if !ok {
				w.Header().Set("Content-Type", "application/json")
				http.Error(w, `{"error":"Unauthorized"}`, http.StatusUnauthorized)
				return
			}
			ctx := auth.ContextWithDriverID(r.Context(), id)
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}
