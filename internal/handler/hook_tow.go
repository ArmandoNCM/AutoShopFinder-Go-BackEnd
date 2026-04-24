package handler

import (
	"log"
	"net/http"
	"strconv"

	"autoshopfinder/golandbackend/internal/auth"
	"autoshopfinder/golandbackend/internal/service"

	"github.com/go-chi/chi/v5"
)

type HookTowHandler struct {
	svc *service.HookTowService
}

func NewHookTowHandler(svc *service.HookTowService) *HookTowHandler {
	return &HookTowHandler{svc: svc}
}

func (h *HookTowHandler) List(w http.ResponseWriter, r *http.Request) {
	if _, ok := auth.DriverIDFromContext(r.Context()); !ok {
		writeErrorMsg(w, http.StatusUnauthorized, "Unauthorized")
		return
	}
	status := r.URL.Query().Get("status")
	items, err := h.svc.List(r.Context(), status)
	if err != nil {
		log.Printf("hook tow list: %v", err)
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "Internal Server Error"})
		return
	}
	writeJSON(w, http.StatusOK, items)
}

func (h *HookTowHandler) Get(w http.ResponseWriter, r *http.Request) {
	if _, ok := auth.DriverIDFromContext(r.Context()); !ok {
		writeErrorMsg(w, http.StatusUnauthorized, "Unauthorized")
		return
	}
	id, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil || id <= 0 {
		writeErrorMsg(w, http.StatusBadRequest, "invalid id")
		return
	}
	item, err := h.svc.Get(r.Context(), id)
	if err != nil {
		log.Printf("hook tow get: %v", err)
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, item)
}

func (h *HookTowHandler) Accept(w http.ResponseWriter, r *http.Request) {
	did, ok := auth.DriverIDFromContext(r.Context())
	if !ok {
		writeErrorMsg(w, http.StatusUnauthorized, "Unauthorized")
		return
	}
	id, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil || id <= 0 {
		writeErrorMsg(w, http.StatusBadRequest, "invalid id")
		return
	}
	item, err := h.svc.Accept(r.Context(), id, did)
	if err != nil {
		log.Printf("hook tow accept: %v", err)
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, item)
}
