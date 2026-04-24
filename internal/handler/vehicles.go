package handler

import (
	"encoding/json"
	"log"
	"net/http"
	"strconv"

	"autoshopfinder/golandbackend/internal/auth"
	"autoshopfinder/golandbackend/internal/domain"
	"autoshopfinder/golandbackend/internal/service"

	"github.com/go-chi/chi/v5"
)

type VehiclesHandler struct {
	svc *service.VehicleService
}

func NewVehiclesHandler(svc *service.VehicleService) *VehiclesHandler {
	return &VehiclesHandler{svc: svc}
}

func (h *VehiclesHandler) List(w http.ResponseWriter, r *http.Request) {
	uid, ok := auth.UserIDFromContext(r.Context())
	if !ok {
		writeErrorMsg(w, http.StatusUnauthorized, "Unauthorized")
		return
	}
	items, err := h.svc.List(r.Context(), uid)
	if err != nil {
		log.Printf("vehicles list: %v", err)
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "Internal Server Error"})
		return
	}
	writeJSON(w, http.StatusOK, items)
}

func (h *VehiclesHandler) Create(w http.ResponseWriter, r *http.Request) {
	uid, ok := auth.UserIDFromContext(r.Context())
	if !ok {
		writeErrorMsg(w, http.StatusUnauthorized, "Unauthorized")
		return
	}
	var req domain.CreateVehicleRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeErrorMsg(w, http.StatusBadRequest, "invalid JSON")
		return
	}
	v, err := h.svc.Create(r.Context(), uid, req)
	if err != nil {
		log.Printf("vehicles create: %v", err)
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, v)
}

func (h *VehiclesHandler) Get(w http.ResponseWriter, r *http.Request) {
	uid, ok := auth.UserIDFromContext(r.Context())
	if !ok {
		writeErrorMsg(w, http.StatusUnauthorized, "Unauthorized")
		return
	}
	id, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil || id <= 0 {
		writeErrorMsg(w, http.StatusBadRequest, "invalid id")
		return
	}
	v, err := h.svc.Get(r.Context(), uid, id)
	if err != nil {
		log.Printf("vehicles get: %v", err)
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, v)
}

func (h *VehiclesHandler) Patch(w http.ResponseWriter, r *http.Request) {
	uid, ok := auth.UserIDFromContext(r.Context())
	if !ok {
		writeErrorMsg(w, http.StatusUnauthorized, "Unauthorized")
		return
	}
	id, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil || id <= 0 {
		writeErrorMsg(w, http.StatusBadRequest, "invalid id")
		return
	}
	var req domain.PatchVehicleRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeErrorMsg(w, http.StatusBadRequest, "invalid JSON")
		return
	}
	v, err := h.svc.Patch(r.Context(), uid, id, req)
	if err != nil {
		log.Printf("vehicles patch: %v", err)
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, v)
}

func (h *VehiclesHandler) Delete(w http.ResponseWriter, r *http.Request) {
	uid, ok := auth.UserIDFromContext(r.Context())
	if !ok {
		writeErrorMsg(w, http.StatusUnauthorized, "Unauthorized")
		return
	}
	id, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil || id <= 0 {
		writeErrorMsg(w, http.StatusBadRequest, "invalid id")
		return
	}
	if err := h.svc.Delete(r.Context(), uid, id); err != nil {
		log.Printf("vehicles delete: %v", err)
		writeError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
