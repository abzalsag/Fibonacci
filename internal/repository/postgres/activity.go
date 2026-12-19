package postgres

import (
	"context"

	"github.com/jackc/pgx/v5/pgxpool"
)

type RecentlyViewedProduct struct {
	ProductID    string  `json:"product_id"`
	Title        string  `json:"title"`
	Brand        string  `json:"brand"`
	ImageURL     string  `json:"image_url"`
	LowestPrice  float64 `json:"lowest_price"`
	ViewCount    int     `json:"view_count"`
	LastViewedAt string  `json:"last_viewed_at"`
}

type ActivityRepository struct {
	pool *pgxpool.Pool
}

func NewActivityRepository(pool *pgxpool.Pool) *ActivityRepository {
	return &ActivityRepository{pool: pool}
}

func (r *ActivityRepository) RecordView(
	ctx context.Context,
	userID, productID string,
) error {
	_, err := r.pool.Exec(ctx, `
		INSERT INTO user_product_views (user_id, product_id)
		VALUES ($1::uuid, $2::uuid)
		ON CONFLICT (user_id, product_id)
		DO UPDATE SET
			view_count = user_product_views.view_count + 1,
			last_viewed_at = NOW()
	`, userID, productID)

	return err
}

func (r *ActivityRepository) RecentlyViewed(
	ctx context.Context,
	userID string,
	limit int,
) ([]RecentlyViewedProduct, error) {
	rows, err := r.pool.Query(ctx, `
		SELECT
			p.id::text,
			p.title,
			COALESCE(p.brand, ''),
			COALESCE(p.image_url, ''),
			COALESCE((
				SELECT MIN(o.price)::float8
				FROM catalog_offers o
				WHERE o.product_id = p.id
			), 0),
			v.view_count,
			v.last_viewed_at::text
		FROM user_product_views v
		JOIN products p ON p.id = v.product_id
		WHERE v.user_id = $1::uuid
		ORDER BY v.last_viewed_at DESC
		LIMIT $2
	`, userID, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	items := make([]RecentlyViewedProduct, 0)

	for rows.Next() {
		var item RecentlyViewedProduct
		if err := rows.Scan(
			&item.ProductID,
			&item.Title,
			&item.Brand,
			&item.ImageURL,
			&item.LowestPrice,
			&item.ViewCount,
			&item.LastViewedAt,
		); err != nil {
			return nil, err
		}
		items = append(items, item)
	}

	return items, rows.Err()
}
