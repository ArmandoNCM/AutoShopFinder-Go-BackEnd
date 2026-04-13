package repository

import (
	"context"
	"database/sql"
	"fmt"
	"strings"
)

// SearchFilters mirrors optional query params from GET /auto-shops/search.
type SearchFilters struct {
	Name       *string
	Brand      *string
	Categories []string
}

// ShopRepository loads shop search data from MySQL.
type ShopRepository interface {
	Search(ctx context.Context, f SearchFilters) ([]ShopRecord, []ShopLinkedName, []ShopLinkedName, []ShopLinkedName, error)
}

type mysqlShopRepository struct {
	db *sql.DB
}

func NewShopRepository(db *sql.DB) ShopRepository {
	return &mysqlShopRepository{db: db}
}

type ShopRecord struct {
	ID        int64
	Name      string
	ImageURL  string
	Rating    float64
	PriceTier int
	Latitude  float64
	Longitude float64
}

type ShopLinkedName struct {
	ShopID int64
	ID     string
	Name   string
}

func (r *mysqlShopRepository) Search(ctx context.Context, f SearchFilters) ([]ShopRecord, []ShopLinkedName, []ShopLinkedName, []ShopLinkedName, error) {
	var conditions []string
	var params []any

	if f.Name != nil && strings.TrimSpace(*f.Name) != "" {
		trimmed := strings.TrimSpace(*f.Name)
		pattern := "%" + EscapeLikePattern(trimmed) + "%"
		conditions = append(conditions, "LOWER(s.name) LIKE LOWER(?) ESCAPE '\\\\'")
		params = append(params, pattern)
	}

	if f.Brand != nil && strings.TrimSpace(*f.Brand) != "" {
		b := strings.TrimSpace(*f.Brand)
		conditions = append(conditions, `EXISTS (
          SELECT 1 FROM auto_shop_brand sb
          INNER JOIN brand b ON b.id = sb.brand_id
          WHERE sb.auto_shop_id = s.id
            AND (LOWER(b.id) = LOWER(?) OR LOWER(b.name) = LOWER(?))
        )`)
		params = append(params, b, b)
	}

	if len(f.Categories) > 0 {
		orClauses := make([]string, len(f.Categories))
		for i := range f.Categories {
			orClauses[i] = "(LOWER(cat.id) = LOWER(?) OR LOWER(cat.name) = LOWER(?))"
		}
		existsSQL := fmt.Sprintf(`EXISTS (
          SELECT 1 FROM auto_shop_category ac
          INNER JOIN category cat ON cat.id = ac.category_id
          WHERE ac.auto_shop_id = s.id
            AND (%s)
        )`, strings.Join(orClauses, " OR "))
		conditions = append(conditions, existsSQL)
		for _, c := range f.Categories {
			params = append(params, c, c)
		}
	}

	whereSQL := ""
	if len(conditions) > 0 {
		whereSQL = "WHERE " + strings.Join(conditions, " AND ")
	}

	mainQuery := `
      SELECT
        s.id,
        s.name,
        s.image_url,
        s.rating,
        s.price_tier,
        s.latitude,
        s.longitude
      FROM auto_shop s
      ` + whereSQL + `
      ORDER BY s.id
    `

	rows, err := r.db.QueryContext(ctx, mainQuery, params...)
	if err != nil {
		return nil, nil, nil, nil, err
	}
	defer rows.Close()

	var shops []ShopRecord
	for rows.Next() {
		var rec ShopRecord
		if err := rows.Scan(
			&rec.ID,
			&rec.Name,
			&rec.ImageURL,
			&rec.Rating,
			&rec.PriceTier,
			&rec.Latitude,
			&rec.Longitude,
		); err != nil {
			return nil, nil, nil, nil, err
		}
		shops = append(shops, rec)
	}
	if err := rows.Err(); err != nil {
		return nil, nil, nil, nil, err
	}

	if len(shops) == 0 {
		return shops, nil, nil, nil, nil
	}

	placeholders := strings.Repeat("?,", len(shops))
	placeholders = placeholders[:len(placeholders)-1]
	inArgs := make([]any, len(shops))
	for i, s := range shops {
		inArgs[i] = s.ID
	}

	catQuery := `
      SELECT ac.auto_shop_id AS shop_id, c.id, c.name
      FROM auto_shop_category ac
      INNER JOIN category c ON c.id = ac.category_id
      WHERE ac.auto_shop_id IN (` + placeholders + `)
      ORDER BY c.id
    `
	catRows, err := r.db.QueryContext(ctx, catQuery, inArgs...)
	if err != nil {
		return nil, nil, nil, nil, err
	}
	defer catRows.Close()

	var cats []ShopLinkedName
	for catRows.Next() {
		var ln ShopLinkedName
		if err := catRows.Scan(&ln.ShopID, &ln.ID, &ln.Name); err != nil {
			return nil, nil, nil, nil, err
		}
		cats = append(cats, ln)
	}
	if err := catRows.Err(); err != nil {
		return nil, nil, nil, nil, err
	}

	pmQuery := `
      SELECT ap.auto_shop_id AS shop_id, p.id, p.name
      FROM auto_shop_payment_method ap
      INNER JOIN payment_method p ON p.id = ap.payment_method_id
      WHERE ap.auto_shop_id IN (` + placeholders + `)
      ORDER BY p.id
    `
	pmRows, err := r.db.QueryContext(ctx, pmQuery, inArgs...)
	if err != nil {
		return nil, nil, nil, nil, err
	}
	defer pmRows.Close()

	var pms []ShopLinkedName
	for pmRows.Next() {
		var ln ShopLinkedName
		if err := pmRows.Scan(&ln.ShopID, &ln.ID, &ln.Name); err != nil {
			return nil, nil, nil, nil, err
		}
		pms = append(pms, ln)
	}
	if err := pmRows.Err(); err != nil {
		return nil, nil, nil, nil, err
	}

	brandQuery := `
      SELECT ab.auto_shop_id AS shop_id, b.id, b.name
      FROM auto_shop_brand ab
      INNER JOIN brand b ON b.id = ab.brand_id
      WHERE ab.auto_shop_id IN (` + placeholders + `)
      ORDER BY b.id
    `
	brandRows, err := r.db.QueryContext(ctx, brandQuery, inArgs...)
	if err != nil {
		return nil, nil, nil, nil, err
	}
	defer brandRows.Close()

	var brands []ShopLinkedName
	for brandRows.Next() {
		var ln ShopLinkedName
		if err := brandRows.Scan(&ln.ShopID, &ln.ID, &ln.Name); err != nil {
			return nil, nil, nil, nil, err
		}
		brands = append(brands, ln)
	}
	if err := brandRows.Err(); err != nil {
		return nil, nil, nil, nil, err
	}

	return shops, cats, pms, brands, nil
}
