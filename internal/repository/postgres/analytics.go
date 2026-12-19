package postgres

import (
	"context"

	"github.com/jackc/pgx/v5/pgxpool"
)

type PriceAnalytics struct {
	OfferID      string  `json:"offer_id"`
	ProductID    string  `json:"product_id"`
	StoreName    string  `json:"store_name"`
	CurrentPrice float64 `json:"current_price"`
	LowestPrice  float64 `json:"lowest_price"`
	HighestPrice float64 `json:"highest_price"`
	AveragePrice float64 `json:"average_price"`
	PriceChange  float64 `json:"price_change_percent"`
}

type AnalyticsRepository struct {
	pool *pgxpool.Pool
}

func NewAnalyticsRepository(pool *pgxpool.Pool) *AnalyticsRepository {
	return &AnalyticsRepository{pool: pool}
}

func (r *AnalyticsRepository) ProductPrices(
	ctx context.Context,
	productID string,
) ([]PriceAnalytics, error) {
	rows, err := r.pool.Query(ctx, `
		SELECT
			o.id::text,
			o.product_id::text,
			s.name,
			o.price::float8,
			COALESCE(MIN(ph.price), o.price)::float8,
			COALESCE(MAX(ph.price), o.price)::float8,
			COALESCE(AVG(ph.price), o.price)::float8,
			CASE
				WHEN COALESCE(MIN(ph.price), 0) > 0
				THEN (
					(o.price - MIN(ph.price))
					/ MIN(ph.price) * 100
				)::float8
				ELSE 0
			END
		FROM catalog_offers o
		JOIN stores s ON s.id = o.store_id
		LEFT JOIN price_history ph ON ph.offer_id = o.id
		WHERE o.product_id = $1::uuid
		GROUP BY o.id, o.product_id, s.name, o.price
		ORDER BY o.price ASC
	`, productID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	items := make([]PriceAnalytics, 0)

	for rows.Next() {
		var item PriceAnalytics
		if err := rows.Scan(
			&item.OfferID,
			&item.ProductID,
			&item.StoreName,
			&item.CurrentPrice,
			&item.LowestPrice,
			&item.HighestPrice,
			&item.AveragePrice,
			&item.PriceChange,
		); err != nil {
			return nil, err
		}
		items = append(items, item)
	}

	return items, rows.Err()
}
