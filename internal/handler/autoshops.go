package handler

import (
	"encoding/json"
	"log"
	"net/http"
	"net/url"
	"strings"

	"autoshopfinder/golandbackend/internal/repository"
	"autoshopfinder/golandbackend/internal/service"
)

// AutoShopsHandler serves /auto-shops routes.
type AutoShopsHandler struct {
	svc service.ShopSearch
}

func NewAutoShopsHandler(svc service.ShopSearch) *AutoShopsHandler {
	return &AutoShopsHandler{svc: svc}
}

// SearchFiltersFromQuery maps URL query to repository filters (Express-compatible).
func SearchFiltersFromQuery(q url.Values) repository.SearchFilters {
	var f repository.SearchFilters
	if name := strings.TrimSpace(q.Get("name")); name != "" {
		f.Name = &name
	}
	if brand := strings.TrimSpace(q.Get("brand")); brand != "" {
		f.Brand = &brand
	}
	for _, c := range q["category"] {
		c = strings.TrimSpace(c)
		if c != "" {
			f.Categories = append(f.Categories, c)
		}
	}
	return f
}

func (h *AutoShopsHandler) Search(w http.ResponseWriter, r *http.Request) {
	filters := SearchFiltersFromQuery(r.URL.Query())
	items, err := h.svc.Search(r.Context(), filters)
	if err != nil {
		log.Printf("auto-shops search: %v", err)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusInternalServerError)
		_ = json.NewEncoder(w).Encode(map[string]string{"error": "Internal Server Error"})
		return
	}
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(items)
}
