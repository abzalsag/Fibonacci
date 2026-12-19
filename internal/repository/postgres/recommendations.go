package postgres

import (
	"context"

	"github.com/jackc/pgx/v5/pgxpool"
)

type Recommendation struct {
	ID             string  `json:"id"`
	CategoryID     string  `json:"category_id"`
	Title          string  `json:"title"`
	Brand          string  `json:"brand"`
	Model          string  `json:"model"`
	Description    string  `json:"description"`
	ImageURL       string  `json:"image_url"`
	CheapestPrice  float64 `json:"cheapest_price"`
	OfferCount     int     `json:"offer_count"`
	RelevanceScore int     `json:"relevance_score"`
}

type RecommendationsRepository struct {
	pool *pgxpool.Pool
}

func NewRecommendationsRepository(pool *pgxpool.Pool) *RecommendationsRepository {
	return &RecommendationsRepository{pool: pool}
}

func (r *RecommendationsRepository) List(
	ctx context.Context,
	userID string,
	limit int,
) ([]Recommendation, error) {
	rows, err := r.pool.Query(ctx, `
		WITH preferred_categories AS (
			SELECT p.category_id, COUNT(*) AS score
			FROM favorites f
			JOIN products p ON p.id = f.product_id
			WHERE f.user_id = $1::uuid
			GROUP BY p.category_id
		)
		SELECT
			p.id::text,
			p.category_id::text,
			p.title,
			COALESCE(p.brand, ''),
			COALESCE(p.model, ''),
			COALESCE(p.description, ''),
			COALESCE(p.image_url, ''),
			COALESCE(MIN(o.price), 0)::float8,
			COUNT(o.id)::int,
			COALESCE(pc.score, 0)::int
		FROM products p
		LEFT JOIN catalog_offers o ON o.product_id = p.id
		LEFT JOIN preferred_categories pc
			ON pc.category_id = p.category_id
		WHERE NOT EXISTS (
			SELECT 1
			FROM favorites f
			WHERE f.user_id = $1::uuid
			  AND f.product_id = p.id
		)
		GROUP BY p.id, pc.score
		ORDER BY
			COALESCE(pc.score, 0) DESC,
			COUNT(o.id) DESC,
			MIN(o.price) ASC NULLS LAST,
			p.created_at DESC
		LIMIT $2
	`, userID, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	items := make([]Recommendation, 0)

	for rows.Next() {
		var item Recommendation

		if err := rows.Scan(
			&item.ID,
			&item.CategoryID,
			&item.Title,
			&item.Brand,
			&item.Model,
			&item.Description,
			&item.ImageURL,
			&item.CheapestPrice,
			&item.OfferCount,
			&item.RelevanceScore,
		); err != nil {
			return nil, err
		}

		items = append(items, item)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return items, nil
}
