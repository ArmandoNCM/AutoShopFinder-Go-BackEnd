package service

import (
	"context"

	"autoshopfinder/golandbackend/internal/domain"
	"autoshopfinder/golandbackend/internal/repository"
)

// ShopSearch runs auto shop search and maps DB rows to API DTOs.
type ShopSearch interface {
	Search(ctx context.Context, filters repository.SearchFilters) ([]domain.AutoShopSearchItem, error)
}

type shopSearchService struct {
	repo repository.ShopRepository
}

func NewShopSearchService(repo repository.ShopRepository) ShopSearch {
	return &shopSearchService{repo: repo}
}

func (s *shopSearchService) Search(ctx context.Context, filters repository.SearchFilters) ([]domain.AutoShopSearchItem, error) {
	shops, cats, pms, err := s.repo.Search(ctx, filters)
	if err != nil {
		return nil, err
	}
	if len(shops) == 0 {
		return []domain.AutoShopSearchItem{}, nil
	}

	categoriesByShop := make(map[int64][]domain.IDName)
	for _, row := range cats {
		categoriesByShop[row.ShopID] = append(categoriesByShop[row.ShopID], domain.IDName{ID: row.ID, Name: row.Name})
	}
	paymentsByShop := make(map[int64][]domain.IDName)
	for _, row := range pms {
		paymentsByShop[row.ShopID] = append(paymentsByShop[row.ShopID], domain.IDName{ID: row.ID, Name: row.Name})
	}

	out := make([]domain.AutoShopSearchItem, 0, len(shops))
	for _, row := range shops {
		catList := categoriesByShop[row.ID]
		if catList == nil {
			catList = []domain.IDName{}
		}
		pmList := paymentsByShop[row.ID]
		if pmList == nil {
			pmList = []domain.IDName{}
		}
		item := domain.AutoShopSearchItem{
			Name:           row.Name,
			ImageURL:       row.ImageURL,
			Categories:     catList,
			Coordinates:    domain.Coordinates{Latitude: row.Latitude, Longitude: row.Longitude},
			Rating:         row.Rating,
			PaymentMethods: pmList,
			PriceTier:      row.PriceTier,
		}
		if row.BrandID.Valid {
			item.Brand = &domain.Brand{
				ID:   row.BrandID.String,
				Name: row.BrandName.String,
			}
		}
		out = append(out, item)
	}
	return out, nil
}
