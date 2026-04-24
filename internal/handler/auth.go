package handler

import (
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"strings"

	"autoshopfinder/golandbackend/internal/repository"
	"autoshopfinder/golandbackend/internal/service"
)

type AuthHandler struct {
	svc *service.AuthService
}

func NewAuthHandler(svc *service.AuthService) *AuthHandler {
	return &AuthHandler{svc: svc}
}

type signInBody struct {
	Provider string `json:"provider"`
	IDToken  string `json:"id_token"`
}

func (h *AuthHandler) SignIn(w http.ResponseWriter, r *http.Request) {
	var body signInBody
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		writeErrorMsg(w, http.StatusBadRequest, "invalid JSON")
		return
	}
	out, err := h.svc.SignIn(r.Context(), service.SignInInput{Provider: body.Provider, IDToken: body.IDToken})
	if err != nil {
		if errors.Is(err, repository.ErrValidation) {
			writeError(w, err)
			return
		}
		if strings.Contains(err.Error(), "JWT_SECRET") {
			log.Printf("auth sign-in: %v", err)
			writeErrorMsg(w, http.StatusInternalServerError, "server misconfigured")
			return
		}
		if errors.Is(err, repository.ErrConflict) {
			writeError(w, err)
			return
		}
		log.Printf("auth sign-in: %v", err)
		writeErrorMsg(w, http.StatusUnauthorized, "invalid credentials")
		return
	}
	writeJSON(w, http.StatusOK, out)
}
