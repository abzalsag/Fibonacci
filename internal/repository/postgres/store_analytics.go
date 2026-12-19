package postgres

import (
	"context"

	"github.com/jackc/pgx/v5/pgxpool"
)

type StoreAnalytics struct {
	StoreID          string  `json:"store_id"`
	StoreName        string  `json:"store_name"`
	OfferCount       int     `json:"offer_count"`
	ProductCount     int     `json:"product_count"`
	AveragePrice     float64 `json:"average_price"`
	LowestPrice      float64 `json:"lowest_price"`
	HighestPrice     float64 `json:"highest_price"`
	CheapestWins     int     `json:"cheapest_wins"`
	CompetitiveScore float64 `json:"competitive_score"`
}

type StoreAnalyticsRepository struct {
	pool *pgxpool.Pool
}

func NewStoreAnalyticsRepository(pool *pgxpool.Pool) *StoreAnalyticsRepository {
	return &StoreAnalyticsRepository{pool: pool}
}

func (r *StoreAnalyticsRepository) List(
	ctx context.Context,
) ([]StoreAnalytics, error) {
	rows, err := r.pool.Query(ctx, `
		WITH product_minimums AS (
			SELECT product_id, MIN(price) AS min_price
			FROM catalog_offers
			GROUP BY product_id
		)
		SELECT
			s.id::text,
			s.name,
			COUNT(o.id)::int,
			COUNT(DISTINCT o.product_id)::int,
			COALESCE(AVG(o.price), 0)::float8,
			COALESCE(MIN(o.price), 0)::float8,
			COALESCE(MAX(o.price), 0)::float8,
			COUNT(o.id) FILTER (
				WHERE o.price = pm.min_price
			)::int,
			CASE
				WHEN COUNT(o.id) = 0 THEN 0
				ELSE (
					COUNT(o.id) FILTER (WHERE o.price = pm.min_price)::float8
					/ COUNT(o.id)::float8
				) * 100
			END
		FROM stores s
		LEFT JOIN catalog_offers o ON o.store_id = s.id
		LEFT JOIN product_minimums pm ON pm.product_id = o.product_id
		WHERE s.is_active = TRUE
		GROUP BY s.id, s.name
		ORDER BY COUNT(o.id) FILTER (
			WHERE o.price = pm.min_price
		) DESC, COUNT(o.id) DESC
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	items := make([]StoreAnalytics, 0)

	for rows.Next() {
		var item StoreAnalytics
		if err := rows.Scan(
			&item.StoreID,
			&item.StoreName,
			&item.OfferCount,
			&item.ProductCount,
			&item.AveragePrice,
			&item.LowestPrice,
			&item.HighestPrice,
			&item.CheapestWins,
			&item.CompetitiveScore,
		); err != nil {
			return nil, err
		}
		items = append(items, item)
	}

	return items, rows.Err()
}
