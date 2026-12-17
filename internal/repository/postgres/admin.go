package postgres

import (
	"context"

	"github.com/jackc/pgx/v5/pgxpool"
)

type AdminDashboard struct {
	UserCount         int64   `json:"user_count"`
	ProductCount      int64   `json:"product_count"`
	CategoryCount     int64   `json:"category_count"`
	StoreCount        int64   `json:"store_count"`
	OfferCount        int64   `json:"offer_count"`
	ActiveOffers      int64   `json:"active_offers"`
	AveragePrice      float64 `json:"average_price"`
	PriceHistoryCount int64   `json:"price_history_count"`
	FavoriteCount     int64   `json:"favorite_count"`
	AlertCount        int64   `json:"alert_count"`
}

type AdminRepository struct {
	pool *pgxpool.Pool
}

func NewAdminRepository(pool *pgxpool.Pool) *AdminRepository {
	return &AdminRepository{pool: pool}
}

func (r *AdminRepository) Dashboard(ctx context.Context) (*AdminDashboard, error) {
	result := &AdminDashboard{}

	err := r.pool.QueryRow(ctx, `
		SELECT
			(SELECT COUNT(*) FROM users),
			(SELECT COUNT(*) FROM products),
			(SELECT COUNT(*) FROM categories),
			(SELECT COUNT(*) FROM stores),
			(SELECT COUNT(*) FROM offers),
			(SELECT COUNT(*) FROM offers WHERE availability = 'in_stock'),
			(SELECT COALESCE(AVG(price), 0)::float8 FROM offers),
			(SELECT COUNT(*) FROM price_history),
			(SELECT COUNT(*) FROM favorites),
			(SELECT COUNT(*) FROM price_alerts WHERE is_active = TRUE)
	`).Scan(
		&result.UserCount,
		&result.ProductCount,
		&result.CategoryCount,
		&result.StoreCount,
		&result.OfferCount,
		&result.ActiveOffers,
		&result.AveragePrice,
		&result.PriceHistoryCount,
		&result.FavoriteCount,
		&result.AlertCount,
	)
	if err != nil {
		return nil, err
	}

	return result, nil
}
