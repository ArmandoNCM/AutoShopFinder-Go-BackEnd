package handler

import (
	"encoding/json"
	"log"
	"net/http"

	"autoshopfinder/golandbackend/internal/auth"
	"autoshopfinder/golandbackend/internal/domain"
	"autoshopfinder/golandbackend/internal/service"
)

type TowRequestsHandler struct {
	svc *service.TowService
}

func NewTowRequestsHandler(svc *service.TowService) *TowRequestsHandler {
	return &TowRequestsHandler{svc: svc}
}

func (h *TowRequestsHandler) Create(w http.ResponseWriter, r *http.Request) {
	uid, ok := auth.UserIDFromContext(r.Context())
	if !ok {
		writeErrorMsg(w, http.StatusUnauthorized, "Unauthorized")
		return
	}
	var req domain.CreateTowRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeErrorMsg(w, http.StatusBadRequest, "invalid JSON")
		return
	}
	out, err := h.svc.Create(r.Context(), uid, req)
	if err != nil {
		log.Printf("tow create: %v", err)
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, out)
}
