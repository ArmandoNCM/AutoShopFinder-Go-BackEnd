package service

import (
	"context"
	"database/sql"
	"strings"
	"time"

	"autoshopfinder/golandbackend/internal/domain"
	"autoshopfinder/golandbackend/internal/repository"
)

type HookTowService struct {
	db   *sql.DB
	tows repository.TowRepository
}

func NewHookTowService(db *sql.DB, tows repository.TowRepository) *HookTowService {
	return &HookTowService{db: db, tows: tows}
}

func (s *HookTowService) List(ctx context.Context, status string) ([]domain.TowTruckRequest, error) {
	status = strings.TrimSpace(status)
	if status == "" {
		status = "OPEN"
	}
	rows, err := s.tows.ListByStatus(ctx, s.db, status)
	if err != nil {
		return nil, err
	}
	out := make([]domain.TowTruckRequest, 0, len(rows))
	for _, r := range rows {
		out = append(out, mapTowRow(r))
	}
	return out, nil
}

func (s *HookTowService) Get(ctx context.Context, id int64) (domain.TowTruckRequest, error) {
	var out domain.TowTruckRequest
	row, err := s.tows.GetByID(ctx, s.db, id)
	if err != nil {
		return out, err
	}
	if row == nil {
		return out, repository.ErrNotFound
	}
	return mapTowRow(*row), nil
}

func (s *HookTowService) Accept(ctx context.Context, id int64, driverID int64) (domain.TowTruckRequest, error) {
	var out domain.TowTruckRequest
	tx, err := s.db.BeginTx(ctx, &sql.TxOptions{Isolation: sql.LevelReadCommitted})
	if err != nil {
		return out, err
	}
	defer func() { _ = tx.Rollback() }()
	at := time.Now().UTC()
	if err := s.tows.TryAccept(ctx, tx, id, driverID, at); err != nil {
		return out, err
	}
	if err := tx.Commit(); err != nil {
		return out, err
	}
	row, err := s.tows.GetByID(ctx, s.db, id)
	if err != nil {
		return out, err
	}
	if row == nil {
		return out, repository.ErrNotFound
	}
	return mapTowRow(*row), nil
}
