package postgres

import (
	"context"

	"github.com/jackc/pgx/v5/pgxpool"
)

type FeaturesRepository struct {
	db *pgxpool.Pool
}

func NewFeaturesRepository(db *pgxpool.Pool) *FeaturesRepository {
	return &FeaturesRepository{db: db}
}

type PriceHistoryItem struct {
	Price      float64 `json:"price"`
	RecordedAt string  `json:"recorded_at"`
}

type Favorite struct {
	ProductID string  `json:"product_id"`
	Title     string  `json:"title"`
	ImageURL  *string `json:"image_url"`
}

type PriceAlert struct {
	ID          string  `json:"id"`
	ProductID   string  `json:"product_id"`
	TargetPrice float64 `json:"target_price"`
	IsActive    bool    `json:"is_active"`
}

func (r *FeaturesRepository) AddFavorite(ctx context.Context, userID, productID string) error {
	_, err := r.db.Exec(ctx, `
		INSERT INTO favorites(user_id, product_id)
		VALUES($1, $2)
		ON CONFLICT(user_id, product_id) DO NOTHING
	`, userID, productID)
	return err
}

func (r *FeaturesRepository) RemoveFavorite(ctx context.Context, userID, productID string) error {
	_, err := r.db.Exec(ctx, `
		DELETE FROM favorites
		WHERE user_id = $1 AND product_id = $2
	`, userID, productID)
	return err
}

func (r *FeaturesRepository) ListFavorites(ctx context.Context, userID string) ([]Favorite, error) {
	rows, err := r.db.Query(ctx, `
		SELECT p.id, p.title, p.image_url
		FROM favorites f
		JOIN products p ON p.id = f.product_id
		WHERE f.user_id = $1
		ORDER BY f.created_at DESC
	`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	items := make([]Favorite, 0)
	for rows.Next() {
		var item Favorite
		if err := rows.Scan(&item.ProductID, &item.Title, &item.ImageURL); err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	return items, rows.Err()
}

func (r *FeaturesRepository) CreatePriceAlert(ctx context.Context, userID, productID string, target float64) (*PriceAlert, error) {
	var item PriceAlert
	err := r.db.QueryRow(ctx, `
		INSERT INTO price_alerts(user_id, product_id, target_price)
		VALUES($1, $2, $3)
		ON CONFLICT(user_id, product_id)
		DO UPDATE SET target_price = EXCLUDED.target_price, is_active = TRUE
		RETURNING id, product_id, target_price, is_active
	`, userID, productID, target).Scan(
		&item.ID, &item.ProductID, &item.TargetPrice, &item.IsActive,
	)
	return &item, err
}

func (r *FeaturesRepository) ListPriceAlerts(ctx context.Context, userID string) ([]PriceAlert, error) {
	rows, err := r.db.Query(ctx, `
		SELECT id, product_id, target_price, is_active
		FROM price_alerts
		WHERE user_id = $1
		ORDER BY created_at DESC
	`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	items := make([]PriceAlert, 0)
	for rows.Next() {
		var item PriceAlert
		if err := rows.Scan(&item.ID, &item.ProductID, &item.TargetPrice, &item.IsActive); err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	return items, rows.Err()
}

func (r *FeaturesRepository) DeletePriceAlert(ctx context.Context, userID, alertID string) error {
	_, err := r.db.Exec(ctx, `
		DELETE FROM price_alerts
		WHERE id = $1 AND user_id = $2
	`, alertID, userID)
	return err
}

func (r *FeaturesRepository) PriceHistory(ctx context.Context, offerID string) ([]PriceHistoryItem, error) {
	rows, err := r.db.Query(ctx, `
		SELECT price, recorded_at::text
		FROM price_history
		WHERE offer_id = $1 AND recorded_at >= now() - interval '180 days'
        ORDER BY recorded_at DESC
	`, offerID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	items := make([]PriceHistoryItem, 0)
	for rows.Next() {
		var item PriceHistoryItem
		if err := rows.Scan(&item.Price, &item.RecordedAt); err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	return items, rows.Err()
}

func (r *FeaturesRepository) RecordPrice(ctx context.Context, offerID string, price float64) error {
	_, err := r.db.Exec(ctx, `
		INSERT INTO price_history(offer_id, price)
		VALUES($1, $2)
	`, offerID, price)
	return err
}
