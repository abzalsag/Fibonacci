package postgres

import (
	"context"

	"github.com/jackc/pgx/v5/pgxpool"
)

type SearchFilters struct {
	Query      string
	CategoryID string
	StoreID    string
	MinPrice   float64
	MaxPrice   float64
	Sort       string
	Limit      int
	Offset     int
}

type SearchResult struct {
	ID          string  `json:"id"`
	CategoryID  string  `json:"category_id"`
	Title       string  `json:"title"`
	Brand       string  `json:"brand"`
	Model       string  `json:"model"`
	ImageURL    string  `json:"image_url"`
	LowestPrice float64 `json:"lowest_price"`
	OfferCount  int     `json:"offer_count"`
}

type SearchRepository struct {
	pool *pgxpool.Pool
}

func NewSearchRepository(pool *pgxpool.Pool) *SearchRepository {
	return &SearchRepository{pool: pool}
}

func (r *SearchRepository) Search(
	ctx context.Context,
	f SearchFilters,
) ([]SearchResult, error) {
	sort := "lowest_price ASC NULLS LAST"
	switch f.Sort {
	case "price_desc":
		sort = "lowest_price DESC NULLS LAST"
	case "title":
		sort = "p.title ASC"
	}

	query := `
		SELECT
			p.id::text,
			p.category_id::text,
			p.title,
			COALESCE(p.brand, ''),
			COALESCE(p.model, ''),
			COALESCE(p.image_url, ''),
			COALESCE(MIN(o.price), 0)::float8 AS lowest_price,
			COUNT(o.id)::int
		FROM products p
		LEFT JOIN catalog_offers o ON o.product_id = p.id
		WHERE
			($1 = '' OR p.title ILIKE '%' || $1 || '%'
			 OR p.brand ILIKE '%' || $1 || '%'
			 OR p.model ILIKE '%' || $1 || '%')
			AND ($2 = '' OR p.category_id = NULLIF($2, '')::uuid)
			AND ($3 = 0 OR o.price >= $3)
			AND ($4 = 0 OR o.price <= $4)
			AND ($5 = '' OR EXISTS (
				SELECT 1 FROM catalog_offers so
				WHERE so.product_id = p.id
				  AND so.store_id = NULLIF($5, '')::uuid
			))
		GROUP BY p.id
	`

	query += " ORDER BY " + sort + " LIMIT $6 OFFSET $7"

	rows, err := r.pool.Query(
		ctx, query,
		f.Query, f.CategoryID, f.MinPrice, f.MaxPrice,
		f.StoreID, f.Limit, f.Offset,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	items := make([]SearchResult, 0)

	for rows.Next() {
		var item SearchResult
		if err := rows.Scan(
			&item.ID,
			&item.CategoryID,
			&item.Title,
			&item.Brand,
			&item.Model,
			&item.ImageURL,
			&item.LowestPrice,
			&item.OfferCount,
		); err != nil {
			return nil, err
		}
		items = append(items, item)
	}

	return items, rows.Err()
}
