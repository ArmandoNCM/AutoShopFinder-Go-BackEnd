package handler

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"autoshopfinder/golandbackend/internal/config"
	"autoshopfinder/golandbackend/internal/repository"
	"autoshopfinder/golandbackend/internal/service"
)

func TestAuthSignIn_validation(t *testing.T) {
	h := &AuthHandler{svc: service.NewAuthService(nil, repository.NewUserRepository(), config.Config{
		JWTSecret: "x",
	})}
	var buf bytes.Buffer
	_ = json.NewEncoder(&buf).Encode(map[string]string{"provider": "x", "id_token": ""})
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/auth/sign-in", &buf)
	h.SignIn(rec, req)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("status %d", rec.Code)
	}
}
