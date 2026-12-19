package postgres

import (
	"context"

	"github.com/jackc/pgx/v5/pgxpool"
)

type PriceTrend struct {
	Date       string  `json:"date"`
	MinPrice   float64 `json:"min_price"`
	MaxPrice   float64 `json:"max_price"`
	AvgPrice   float64 `json:"average_price"`
	OfferCount int64   `json:"offer_count"`
}

type Collection struct {
	ID           string `json:"id"`
	Name         string `json:"name"`
	Description  string `json:"description"`
	ProductCount int64  `json:"product_count"`
	CreatedAt    string `json:"created_at"`
}

type StoreSubscription struct {
	StoreID   string `json:"store_id"`
	StoreName string `json:"store_name"`
	StoreSlug string `json:"store_slug"`
	CreatedAt string `json:"created_at"`
}

type ProductReport struct {
	ID          string `json:"id"`
	ProductID   string `json:"product_id,omitempty"`
	StoreID     string `json:"store_id,omitempty"`
	ReportType  string `json:"report_type"`
	Description string `json:"description"`
	Status      string `json:"status"`
	CreatedAt   string `json:"created_at"`
}

type ExtrasRepository struct {
	pool *pgxpool.Pool
}

func NewExtrasRepository(pool *pgxpool.Pool) *ExtrasRepository {
	return &ExtrasRepository{pool: pool}
}

func (r *ExtrasRepository) PriceTrends(ctx context.Context, productID string, days int) ([]PriceTrend, error) {
	rows, err := r.pool.Query(ctx, `
		SELECT
			to_char(date_trunc('day', ph.recorded_at), 'YYYY-MM-DD'),
			MIN(ph.price)::float8,
			MAX(ph.price)::float8,
			AVG(ph.price)::float8,
			COUNT(DISTINCT ph.offer_id)
		FROM price_history ph
		JOIN catalog_offers o ON o.id = ph.offer_id
		WHERE o.product_id = $1
		  AND ph.recorded_at >= NOW() - ($2 * INTERVAL '1 day')
		GROUP BY date_trunc('day', ph.recorded_at)
		ORDER BY date_trunc('day', ph.recorded_at)
	`, productID, days)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	result := make([]PriceTrend, 0)
	for rows.Next() {
		var item PriceTrend
		if err := rows.Scan(
			&item.Date,
			&item.MinPrice,
			&item.MaxPrice,
			&item.AvgPrice,
			&item.OfferCount,
		); err != nil {
			return nil, err
		}
		result = append(result, item)
	}
	return result, rows.Err()
}

func (r *ExtrasRepository) CreateCollection(ctx context.Context, userID, name, description string) (*Collection, error) {
	item := &Collection{}
	err := r.pool.QueryRow(ctx, `
		INSERT INTO product_collections (user_id, name, description)
		VALUES ($1, $2, $3)
		RETURNING id::text, name, description, 0, created_at::text
	`, userID, name, description).Scan(
		&item.ID,
		&item.Name,
		&item.Description,
		&item.ProductCount,
		&item.CreatedAt,
	)
	return item, err
}

func (r *ExtrasRepository) ListCollections(ctx context.Context, userID string) ([]Collection, error) {
	rows, err := r.pool.Query(ctx, `
		SELECT c.id::text, c.name, c.description,
			COUNT(ci.product_id), c.created_at::text
		FROM product_collections c
		LEFT JOIN collection_items ci ON ci.collection_id = c.id
		WHERE c.user_id = $1
		GROUP BY c.id
		ORDER BY c.created_at DESC
	`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	result := make([]Collection, 0)
	for rows.Next() {
		var item Collection
		if err := rows.Scan(
			&item.ID,
			&item.Name,
			&item.Description,
			&item.ProductCount,
			&item.CreatedAt,
		); err != nil {
			return nil, err
		}
		result = append(result, item)
	}
	return result, rows.Err()
}

func (r *ExtrasRepository) AddCollectionItem(ctx context.Context, userID, collectionID, productID string) error {
	_, err := r.pool.Exec(ctx, `
		INSERT INTO collection_items (collection_id, product_id)
		SELECT c.id, p.id
		FROM product_collections c
		CROSS JOIN products p
		WHERE c.id = $1 AND c.user_id = $2 AND p.id = $3
		ON CONFLICT DO NOTHING
	`, collectionID, userID, productID)
	return err
}

func (r *ExtrasRepository) RemoveCollectionItem(ctx context.Context, userID, collectionID, productID string) error {
	_, err := r.pool.Exec(ctx, `
		DELETE FROM collection_items ci
		USING product_collections c
		WHERE ci.collection_id = c.id
		  AND c.id = $1 AND c.user_id = $2
		  AND ci.product_id = $3
	`, collectionID, userID, productID)
	return err
}

func (r *ExtrasRepository) SubscribeStore(ctx context.Context, userID, storeID string) error {
	_, err := r.pool.Exec(ctx, `
		INSERT INTO store_subscriptions (user_id, store_id)
		SELECT $1, id FROM stores WHERE id = $2
		ON CONFLICT DO NOTHING
	`, userID, storeID)
	return err
}

func (r *ExtrasRepository) UnsubscribeStore(ctx context.Context, userID, storeID string) error {
	_, err := r.pool.Exec(ctx, `
		DELETE FROM store_subscriptions
		WHERE user_id = $1 AND store_id = $2
	`, userID, storeID)
	return err
}

func (r *ExtrasRepository) ListSubscriptions(ctx context.Context, userID string) ([]StoreSubscription, error) {
	rows, err := r.pool.Query(ctx, `
		SELECT s.id::text, s.name, s.slug, ss.created_at::text
		FROM store_subscriptions ss
		JOIN stores s ON s.id = ss.store_id
		WHERE ss.user_id = $1
		ORDER BY ss.created_at DESC
	`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	result := make([]StoreSubscription, 0)
	for rows.Next() {
		var item StoreSubscription
		if err := rows.Scan(
			&item.StoreID,
			&item.StoreName,
			&item.StoreSlug,
			&item.CreatedAt,
		); err != nil {
			return nil, err
		}
		result = append(result, item)
	}
	return result, rows.Err()
}

func (r *ExtrasRepository) CreateReport(
	ctx context.Context,
	userID, productID, storeID, reportType, description string,
) (*ProductReport, error) {
	item := &ProductReport{}
	err := r.pool.QueryRow(ctx, `
		INSERT INTO product_reports
			(user_id, product_id, store_id, report_type, description)
		VALUES (
			$1,
			NULLIF($2, '')::uuid,
			NULLIF($3, '')::uuid,
			$4,
			$5
		)
		RETURNING id::text,
			COALESCE(product_id::text, ''),
			COALESCE(store_id::text, ''),
			report_type, description, status, created_at::text
	`, userID, productID, storeID, reportType, description).Scan(
		&item.ID,
		&item.ProductID,
		&item.StoreID,
		&item.ReportType,
		&item.Description,
		&item.Status,
		&item.CreatedAt,
	)
	return item, err
}

func (r *ExtrasRepository) ListReports(ctx context.Context, userID string) ([]ProductReport, error) {
	rows, err := r.pool.Query(ctx, `
		SELECT id::text,
			COALESCE(product_id::text, ''),
			COALESCE(store_id::text, ''),
			report_type, description, status, created_at::text
		FROM product_reports
		WHERE user_id = $1
		ORDER BY created_at DESC
	`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	result := make([]ProductReport, 0)
	for rows.Next() {
		var item ProductReport
		if err := rows.Scan(
			&item.ID,
			&item.ProductID,
			&item.StoreID,
			&item.ReportType,
			&item.Description,
			&item.Status,
			&item.CreatedAt,
		); err != nil {
			return nil, err
		}
		result = append(result, item)
	}
	return result, rows.Err()
}
