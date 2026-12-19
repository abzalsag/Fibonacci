package postgres

import (
	"context"

	"github.com/jackc/pgx/v5/pgxpool"
)

type Coupon struct {
	ID            string  `json:"id"`
	Code          string  `json:"code"`
	Description   string  `json:"description"`
	DiscountType  string  `json:"discount_type"`
	DiscountValue float64 `json:"discount_value"`
	StoreID       string  `json:"store_id,omitempty"`
	ExpiresAt     *string `json:"expires_at,omitempty"`
	DataSource    string  `json:"data_source"`
}

type WatchItem struct {
	ID           string  `json:"id"`
	ProductID    string  `json:"product_id"`
	Title        string  `json:"title"`
	Brand        string  `json:"brand"`
	TargetPrice  float64 `json:"target_price"`
	CurrentPrice float64 `json:"current_price"`
	CreatedAt    string  `json:"created_at"`
}

type ActivitySummary struct {
	TotalEvents int64 `json:"total_events"`
	Views       int64 `json:"views"`
	Searches    int64 `json:"searches"`
	Favorites   int64 `json:"favorites"`
	OtherEvents int64 `json:"other_events"`
}

type ActivityEvent struct {
	ID         string `json:"id"`
	EventType  string `json:"event_type"`
	EntityType string `json:"entity_type"`
	EntityID   string `json:"entity_id,omitempty"`
	CreatedAt  string `json:"created_at"`
}

type GrowthRepository struct {
	pool *pgxpool.Pool
}

func NewGrowthRepository(pool *pgxpool.Pool) *GrowthRepository {
	return &GrowthRepository{pool: pool}
}

func (r *GrowthRepository) ListCoupons(ctx context.Context, limit int) ([]Coupon, error) {
	rows, err := r.pool.Query(ctx, `
		SELECT id::text, code, description, discount_type,
			discount_value::float8, COALESCE(store_id::text, ''),
			CASE WHEN expires_at IS NULL THEN NULL ELSE expires_at::text END,
			data_source
		FROM coupons
		WHERE is_active = TRUE
		  AND starts_at <= NOW()
		  AND (expires_at IS NULL OR expires_at > NOW())
		  AND (usage_limit IS NULL OR usage_count < usage_limit)
		ORDER BY discount_value DESC
		LIMIT $1
	`, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	result := make([]Coupon, 0)
	for rows.Next() {
		var item Coupon
		if err := rows.Scan(
			&item.ID,
			&item.Code,
			&item.Description,
			&item.DiscountType,
			&item.DiscountValue,
			&item.StoreID,
			&item.ExpiresAt,
			&item.DataSource,
		); err != nil {
			return nil, err
		}
		result = append(result, item)
	}
	return result, rows.Err()
}

func (r *GrowthRepository) AddWatch(ctx context.Context, userID, productID string, target float64) error {
	_, err := r.pool.Exec(ctx, `
		INSERT INTO product_watchlist (user_id, product_id, target_price)
		SELECT $1, p.id, NULLIF($3, 0)
		FROM products p
		WHERE p.id = $2
		ON CONFLICT (user_id, product_id)
		DO UPDATE SET target_price = EXCLUDED.target_price
	`, userID, productID, target)
	return err
}

func (r *GrowthRepository) ListWatchlist(ctx context.Context, userID string) ([]WatchItem, error) {
	rows, err := r.pool.Query(ctx, `
		SELECT w.id::text, p.id::text, p.title,
			COALESCE(p.brand, ''),
			COALESCE(w.target_price, 0)::float8,
			COALESCE(MIN(o.price), 0)::float8,
			w.created_at::text
		FROM product_watchlist w
		JOIN products p ON p.id = w.product_id
		LEFT JOIN catalog_offers o ON o.product_id = p.id
		WHERE w.user_id = $1
		GROUP BY w.id, p.id
		ORDER BY w.created_at DESC
	`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	result := make([]WatchItem, 0)
	for rows.Next() {
		var item WatchItem
		if err := rows.Scan(
			&item.ID,
			&item.ProductID,
			&item.Title,
			&item.Brand,
			&item.TargetPrice,
			&item.CurrentPrice,
			&item.CreatedAt,
		); err != nil {
			return nil, err
		}
		result = append(result, item)
	}
	return result, rows.Err()
}

func (r *GrowthRepository) RemoveWatch(ctx context.Context, userID, productID string) error {
	_, err := r.pool.Exec(ctx, `
		DELETE FROM product_watchlist
		WHERE user_id = $1 AND product_id = $2
	`, userID, productID)
	return err
}

func (r *GrowthRepository) RecordActivity(
	ctx context.Context,
	userID, eventType, entityType, entityID string,
) error {
	_, err := r.pool.Exec(ctx, `
		INSERT INTO user_activity_events
			(user_id, event_type, entity_type, entity_id)
		VALUES ($1, $2, $3, NULLIF($4, '')::uuid)
	`, userID, eventType, entityType, entityID)
	return err
}

func (r *GrowthRepository) ActivitySummary(ctx context.Context, userID string) (*ActivitySummary, error) {
	result := &ActivitySummary{}

	err := r.pool.QueryRow(ctx, `
		SELECT
			COUNT(*),
			COUNT(*) FILTER (WHERE event_type = 'view'),
			COUNT(*) FILTER (WHERE event_type = 'search'),
			COUNT(*) FILTER (WHERE event_type = 'favorite'),
			COUNT(*) FILTER (WHERE event_type NOT IN ('view', 'search', 'favorite'))
		FROM user_activity_events
		WHERE user_id = $1
	`, userID).Scan(
		&result.TotalEvents,
		&result.Views,
		&result.Searches,
		&result.Favorites,
		&result.OtherEvents,
	)
	if err != nil {
		return nil, err
	}
	return result, nil
}

func (r *GrowthRepository) ListActivity(ctx context.Context, userID string, limit int) ([]ActivityEvent, error) {
	rows, err := r.pool.Query(ctx, `
		SELECT id::text, event_type, entity_type,
			COALESCE(entity_id::text, ''), created_at::text
		FROM user_activity_events
		WHERE user_id = $1
		ORDER BY created_at DESC
		LIMIT $2
	`, userID, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	result := make([]ActivityEvent, 0)
	for rows.Next() {
		var item ActivityEvent
		if err := rows.Scan(
			&item.ID,
			&item.EventType,
			&item.EntityType,
			&item.EntityID,
			&item.CreatedAt,
		); err != nil {
			return nil, err
		}
		result = append(result, item)
	}
	return result, rows.Err()
}

type ExportProduct struct {
	ProductID   string
	Title       string
	Brand       string
	Category    string
	LowestPrice float64
	OfferCount  int64
}

func (r *GrowthRepository) ExportProducts(ctx context.Context) ([]ExportProduct, error) {
	rows, err := r.pool.Query(ctx, `
		SELECT p.id::text, p.title, COALESCE(p.brand, ''),
			COALESCE(c.name, ''),
			COALESCE(MIN(o.price), 0)::float8,
			COUNT(o.id)
		FROM products p
		LEFT JOIN categories c ON c.id = p.category_id
		LEFT JOIN catalog_offers o ON o.product_id = p.id
		GROUP BY p.id, c.name
		ORDER BY p.title
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	result := make([]ExportProduct, 0)
	for rows.Next() {
		var item ExportProduct
		if err := rows.Scan(
			&item.ProductID,
			&item.Title,
			&item.Brand,
			&item.Category,
			&item.LowestPrice,
			&item.OfferCount,
		); err != nil {
			return nil, err
		}
		result = append(result, item)
	}
	return result, rows.Err()
}
