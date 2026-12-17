package postgres

import (
	"context"

	"github.com/jackc/pgx/v5/pgxpool"
)

type Review struct {
	ID        string `json:"id"`
	UserID    string `json:"user_id"`
	FullName  string `json:"full_name"`
	ProductID string `json:"product_id"`
	Rating    int    `json:"rating"`
	Comment   string `json:"comment"`
	CreatedAt string `json:"created_at"`
}

type ReviewSummary struct {
	AverageRating float64 `json:"average_rating"`
	ReviewCount   int64   `json:"review_count"`
}

type ReviewsRepository struct {
	pool *pgxpool.Pool
}

func NewReviewsRepository(pool *pgxpool.Pool) *ReviewsRepository {
	return &ReviewsRepository{pool: pool}
}

func (r *ReviewsRepository) Create(ctx context.Context, userID, productID string, rating int, comment string) (*Review, error) {
	var result Review

	err := r.pool.QueryRow(ctx, `
		INSERT INTO product_reviews (user_id, product_id, rating, comment)
		VALUES ($1, $2, $3, $4)
		ON CONFLICT (user_id, product_id)
		DO UPDATE SET
			rating = EXCLUDED.rating,
			comment = EXCLUDED.comment,
			updated_at = NOW()
		RETURNING id::text, user_id::text, product_id::text,
			rating, comment, created_at::text
	`, userID, productID, rating, comment).Scan(
		&result.ID,
		&result.UserID,
		&result.ProductID,
		&result.Rating,
		&result.Comment,
		&result.CreatedAt,
	)
	if err != nil {
		return nil, err
	}

	return &result, nil
}

func (r *ReviewsRepository) List(ctx context.Context, productID string, limit, offset int) ([]Review, error) {
	rows, err := r.pool.Query(ctx, `
		SELECT pr.id::text, pr.user_id::text,
			COALESCE(u.full_name, 'User'),
			pr.product_id::text, pr.rating, pr.comment,
			pr.created_at::text
		FROM product_reviews pr
		JOIN users u ON u.id = pr.user_id
		WHERE pr.product_id = $1
		ORDER BY pr.created_at DESC
		LIMIT $2 OFFSET $3
	`, productID, limit, offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	result := make([]Review, 0)
	for rows.Next() {
		var item Review
		if err := rows.Scan(
			&item.ID,
			&item.UserID,
			&item.FullName,
			&item.ProductID,
			&item.Rating,
			&item.Comment,
			&item.CreatedAt,
		); err != nil {
			return nil, err
		}
		result = append(result, item)
	}

	return result, rows.Err()
}

func (r *ReviewsRepository) Summary(ctx context.Context, productID string) (*ReviewSummary, error) {
	result := &ReviewSummary{}

	err := r.pool.QueryRow(ctx, `
		SELECT COALESCE(AVG(rating), 0)::float8, COUNT(*)
		FROM product_reviews
		WHERE product_id = $1
	`, productID).Scan(&result.AverageRating, &result.ReviewCount)

	if err != nil {
		return nil, err
	}

	return result, nil
}

func (r *ReviewsRepository) Delete(ctx context.Context, userID, reviewID string) error {
	_, err := r.pool.Exec(ctx, `
		DELETE FROM product_reviews
		WHERE id = $1 AND user_id = $2
	`, reviewID, userID)
	return err
}
