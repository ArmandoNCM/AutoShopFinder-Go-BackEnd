package service

import (
	"encoding/json"
	"strings"
	"testing"

	"autoshopfinder/golandbackend/internal/domain"
)

func TestAutoShopSearchItem_emptySlicesEncodeAsJSONArrays(t *testing.T) {
	item := domain.AutoShopSearchItem{
		Name:           "x",
		ImageURL:       "http://",
		Categories:     []domain.IDName{},
		Coordinates:    domain.Coordinates{},
		PaymentMethods: []domain.IDName{},
		Brands:         []domain.Brand{},
		PriceTier:      1,
	}
	b, err := json.Marshal(item)
	if err != nil {
		t.Fatal(err)
	}
	s := string(b)
	if !strings.Contains(s, `"categories":[]`) || !strings.Contains(s, `"payment_methods":[]`) || !strings.Contains(s, `"brands":[]`) {
		t.Fatalf("expected empty JSON arrays, got %s", s)
	}
}
