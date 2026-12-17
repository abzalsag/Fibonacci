package postgres

import (
	"context"

	"github.com/jackc/pgx/v5/pgxpool"
)

type OperationsRepository struct {
	db *pgxpool.Pool
}

func NewOperationsRepository(db *pgxpool.Pool) *OperationsRepository {
	return &OperationsRepository{db: db}
}

type Report struct {
	ID          string `json:"id"`
	ProductID   string `json:"product_id"`
	UserID      string `json:"user_id"`
	ReportType  string `json:"report_type"`
	Description string `json:"description"`
	Status      string `json:"status"`
	CreatedAt   string `json:"created_at"`
}

type StoreHealth struct {
	ID            string  `json:"id"`
	Name          string  `json:"name"`
	OfferCount    int     `json:"offer_count"`
	ActiveOffers  int     `json:"active_offers"`
	ProductsCount int     `json:"products_count"`
	AveragePrice  float64 `json:"average_price"`
	LastUpdated   *string `json:"last_updated"`
}

type DataQuality struct {
	TotalProducts       int     `json:"total_products"`
	CompleteProducts    int     `json:"complete_products"`
	MissingImages       int     `json:"missing_images"`
	MissingBrands       int     `json:"missing_brands"`
	MissingDescriptions int     `json:"missing_descriptions"`
	QualityPercent      float64 `json:"quality_percent"`
}

type SearchAnalytics struct {
	TotalSearches int `json:"total_searches"`
	UniqueQueries int `json:"unique_queries"`
}

type PopularSearch struct {
	Query string `json:"query"`
	Count int    `json:"count"`
}

func (r *OperationsRepository) IsAdmin(ctx context.Context, userID string) (bool, error) {
	var role string
	err := r.db.QueryRow(ctx,
		`SELECT role FROM users WHERE id = $1::uuid`,
		userID,
	).Scan(&role)
	return role == "admin", err
}

func (r *OperationsRepository) Reports(ctx context.Context, limit int) ([]Report, error) {
	rows, err := r.db.Query(ctx, `
		SELECT id::text, product_id::text, user_id::text,
		       report_type, COALESCE(description, ''),
		       status, created_at::text
		FROM product_reports
		ORDER BY created_at DESC
		LIMIT $1
	`, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	items := make([]Report, 0)
	for rows.Next() {
		var item Report
		if err := rows.Scan(
			&item.ID, &item.ProductID, &item.UserID,
			&item.ReportType, &item.Description,
			&item.Status, &item.CreatedAt,
		); err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	return items, rows.Err()
}

func (r *OperationsRepository) UpdateReportStatus(ctx context.Context, id, status string) error {
	_, err := r.db.Exec(ctx, `
		UPDATE product_reports
		SET status = $2
		WHERE id = $1::uuid
	`, id, status)
	return err
}

func (r *OperationsRepository) StoreHealth(ctx context.Context) ([]StoreHealth, error) {
	rows, err := r.db.Query(ctx, `
		SELECT s.id::text, s.name,
		       COUNT(o.id)::int,
		       COUNT(o.id) FILTER (WHERE o.availability = 'in_stock')::int,
		       COUNT(DISTINCT o.product_id)::int,
		       COALESCE(AVG(o.price), 0)::float8,
		       MAX(o.last_checked_at)::text
		FROM stores s
		LEFT JOIN offers o ON o.store_id = s.id
		GROUP BY s.id
		ORDER BY COUNT(o.id) DESC, s.name
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	items := make([]StoreHealth, 0)
	for rows.Next() {
		var item StoreHealth
		if err := rows.Scan(
			&item.ID, &item.Name, &item.OfferCount,
			&item.ActiveOffers, &item.ProductsCount,
			&item.AveragePrice, &item.LastUpdated,
		); err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	return items, rows.Err()
}

func (r *OperationsRepository) DataQuality(ctx context.Context) (DataQuality, error) {
	var result DataQuality
	err := r.db.QueryRow(ctx, `
		SELECT
			COUNT(*)::int,
			COUNT(*) FILTER (
				WHERE NULLIF(BTRIM(title), '') IS NOT NULL
				  AND NULLIF(BTRIM(brand), '') IS NOT NULL
				  AND NULLIF(BTRIM(description), '') IS NOT NULL
				  AND NULLIF(BTRIM(image_url), '') IS NOT NULL
			)::int,
			COUNT(*) FILTER (WHERE NULLIF(BTRIM(image_url), '') IS NULL)::int,
			COUNT(*) FILTER (WHERE NULLIF(BTRIM(brand), '') IS NULL)::int,
			COUNT(*) FILTER (WHERE NULLIF(BTRIM(description), '') IS NULL)::int
		FROM products
	`).Scan(
		&result.TotalProducts,
		&result.CompleteProducts,
		&result.MissingImages,
		&result.MissingBrands,
		&result.MissingDescriptions,
	)
	if err != nil {
		return result, err
	}
	if result.TotalProducts > 0 {
		result.QualityPercent = float64(result.CompleteProducts) /
			float64(result.TotalProducts) * 100
	}
	return result, nil
}

func (r *OperationsRepository) TrackSearch(ctx context.Context, query string, count int) error {
	_, err := r.db.Exec(ctx, `
		INSERT INTO search_queries(query, results_count)
		VALUES ($1, $2)
	`, query, count)
	return err
}

func (r *OperationsRepository) SearchAnalytics(ctx context.Context) (SearchAnalytics, error) {
	var result SearchAnalytics
	err := r.db.QueryRow(ctx, `
		SELECT COUNT(*)::int, COUNT(DISTINCT LOWER(query))::int
		FROM search_queries
	`).Scan(&result.TotalSearches, &result.UniqueQueries)
	return result, err
}

func (r *OperationsRepository) PopularSearches(ctx context.Context, limit int) ([]PopularSearch, error) {
	rows, err := r.db.Query(ctx, `
		SELECT query, COUNT(*)::int AS search_count
		FROM search_queries
		GROUP BY LOWER(query), query
		ORDER BY search_count DESC, query
		LIMIT $1
	`, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	items := make([]PopularSearch, 0)
	for rows.Next() {
		var item PopularSearch
		if err := rows.Scan(&item.Query, &item.Count); err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	return items, rows.Err()
}
