package handler

import (
	"log"
	"net/http"

	"autoshopfinder/golandbackend/internal/repository"
)

type BrandsHandler struct {
	repo repository.BrandRepository
	db   repository.DBTX
}

func NewBrandsHandler(db repository.DBTX, repo repository.BrandRepository) *BrandsHandler {
	return &BrandsHandler{db: db, repo: repo}
}

func (h *BrandsHandler) List(w http.ResponseWriter, r *http.Request) {
	rows, err := h.repo.List(r.Context(), h.db)
	if err != nil {
		log.Printf("brands list: %v", err)
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "Internal Server Error"})
		return
	}
	type item struct {
		ID   string `json:"id"`
		Name string `json:"name"`
	}
	out := make([]item, 0, len(rows))
	for _, b := range rows {
		out = append(out, item{ID: b.ID, Name: b.Name})
	}
	writeJSON(w, http.StatusOK, out)
}
