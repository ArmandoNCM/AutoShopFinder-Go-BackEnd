package repository

import (
	"context"
	"database/sql"
	"errors"
)

type BrandRow struct {
	ID   string
	Name string
}

type BrandRepository interface {
	List(ctx context.Context, db DBTX) ([]BrandRow, error)
	Exists(ctx context.Context, db DBTX, id string) (bool, error)
}

type mysqlBrandRepository struct{}

func NewBrandRepository() BrandRepository {
	return &mysqlBrandRepository{}
}

func (r *mysqlBrandRepository) List(ctx context.Context, db DBTX) ([]BrandRow, error) {
	rows, err := db.QueryContext(ctx, `SELECT id, name FROM brand ORDER BY name`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []BrandRow
	for rows.Next() {
		var b BrandRow
		if err := rows.Scan(&b.ID, &b.Name); err != nil {
			return nil, err
		}
		out = append(out, b)
	}
	return out, rows.Err()
}

func (r *mysqlBrandRepository) Exists(ctx context.Context, db DBTX, id string) (bool, error) {
	var n int
	err := db.QueryRowContext(ctx, `SELECT 1 FROM brand WHERE id = ? LIMIT 1`, id).Scan(&n)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return false, nil
		}
		return false, err
	}
	return true, nil
}
