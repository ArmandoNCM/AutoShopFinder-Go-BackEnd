package handler

import (
	"encoding/json"
	"log"
	"net/http"

	"autoshopfinder/golandbackend/internal/auth"
	"autoshopfinder/golandbackend/internal/domain"
	"autoshopfinder/golandbackend/internal/service"
)

type UsersHandler struct {
	svc *service.UserService
}

func NewUsersHandler(svc *service.UserService) *UsersHandler {
	return &UsersHandler{svc: svc}
}

func (h *UsersHandler) MeGet(w http.ResponseWriter, r *http.Request) {
	uid, ok := auth.UserIDFromContext(r.Context())
	if !ok {
		writeErrorMsg(w, http.StatusUnauthorized, "Unauthorized")
		return
	}
	u, err := h.svc.Me(r.Context(), uid)
	if err != nil {
		log.Printf("users me: %v", err)
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, u)
}

func (h *UsersHandler) MePatch(w http.ResponseWriter, r *http.Request) {
	uid, ok := auth.UserIDFromContext(r.Context())
	if !ok {
		writeErrorMsg(w, http.StatusUnauthorized, "Unauthorized")
		return
	}
	var req domain.PatchUserRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeErrorMsg(w, http.StatusBadRequest, "invalid JSON")
		return
	}
	u, err := h.svc.PatchMe(r.Context(), uid, req)
	if err != nil {
		log.Printf("users patch: %v", err)
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, u)
}

type phoneChallengeBody struct {
	PhoneE164 string `json:"phone_e164"`
}

func (h *UsersHandler) PhoneChallengeStart(w http.ResponseWriter, r *http.Request) {
	uid, ok := auth.UserIDFromContext(r.Context())
	if !ok {
		writeErrorMsg(w, http.StatusUnauthorized, "Unauthorized")
		return
	}
	var body phoneChallengeBody
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		writeErrorMsg(w, http.StatusBadRequest, "invalid JSON")
		return
	}
	out, err := h.svc.StartPhoneChallenge(r.Context(), uid, body.PhoneE164)
	if err != nil {
		log.Printf("phone challenge: %v", err)
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, out)
}

func (h *UsersHandler) PhoneChallengeVerify(w http.ResponseWriter, r *http.Request) {
	uid, ok := auth.UserIDFromContext(r.Context())
	if !ok {
		writeErrorMsg(w, http.StatusUnauthorized, "Unauthorized")
		return
	}
	var req domain.PhoneChallengeVerifyRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeErrorMsg(w, http.StatusBadRequest, "invalid JSON")
		return
	}
	if err := h.svc.VerifyPhoneChallenge(r.Context(), uid, req); err != nil {
		log.Printf("phone verify: %v", err)
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}
