package handler

import (
	"net/url"
	"testing"
)

func TestSearchFiltersFromQuery(t *testing.T) {
	q := url.Values{}
	q.Set("name", "  Bob's  ")
	q.Set("brand", " acme ")
	q.Add("category", " oil ")
	q.Add("category", "")
	q.Add("category", "brakes")
	got := SearchFiltersFromQuery(q)
	if got.Name == nil || *got.Name != "Bob's" {
		t.Fatalf("name: got %#v", got.Name)
	}
	if got.Brand == nil || *got.Brand != "acme" {
		t.Fatalf("brand: got %#v", got.Brand)
	}
	wantCats := []string{"oil", "brakes"}
	if len(got.Categories) != len(wantCats) {
		t.Fatalf("categories: got %v want %v", got.Categories, wantCats)
	}
	for i, w := range wantCats {
		if got.Categories[i] != w {
			t.Errorf("categories[%d] = %q, want %q", i, got.Categories[i], w)
		}
	}
}

func TestSearchFiltersFromQuery_empty(t *testing.T) {
	got := SearchFiltersFromQuery(url.Values{})
	if got.Name != nil || got.Brand != nil || len(got.Categories) != 0 {
		t.Fatalf("expected empty filters, got %#v", got)
	}
}

func TestSearchFiltersFromQuery_whitespaceOnlyIgnored(t *testing.T) {
	q := url.Values{}
	q.Set("name", "   ")
	q.Set("brand", "\t")
	got := SearchFiltersFromQuery(q)
	if got.Name != nil || got.Brand != nil {
		t.Fatalf("whitespace-only should be ignored: %#v", got)
	}
}
