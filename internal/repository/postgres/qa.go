package postgres

import (
	"context"

	"github.com/jackc/pgx/v5/pgxpool"
)

type Answer struct {
	ID        string `json:"id"`
	UserID    string `json:"user_id"`
	FullName  string `json:"full_name"`
	Answer    string `json:"answer"`
	CreatedAt string `json:"created_at"`
}

type Question struct {
	ID        string   `json:"id"`
	ProductID string   `json:"product_id"`
	UserID    string   `json:"user_id"`
	FullName  string   `json:"full_name"`
	Question  string   `json:"question"`
	CreatedAt string   `json:"created_at"`
	Answers   []Answer `json:"answers"`
}

type QARepository struct {
	pool *pgxpool.Pool
}

func NewQARepository(pool *pgxpool.Pool) *QARepository {
	return &QARepository{pool: pool}
}

func (r *QARepository) CreateQuestion(ctx context.Context, userID, productID, question string) (*Question, error) {
	result := &Question{}

	err := r.pool.QueryRow(ctx, `
		INSERT INTO product_questions (user_id, product_id, question)
		VALUES ($1, $2, $3)
		RETURNING id::text, product_id::text, user_id::text,
			question, created_at::text
	`, userID, productID, question).Scan(
		&result.ID,
		&result.ProductID,
		&result.UserID,
		&result.Question,
		&result.CreatedAt,
	)
	if err != nil {
		return nil, err
	}

	return result, nil
}

func (r *QARepository) CreateAnswer(ctx context.Context, userID, questionID, answer string) (*Answer, error) {
	result := &Answer{}

	err := r.pool.QueryRow(ctx, `
		INSERT INTO product_answers (user_id, question_id, answer)
		SELECT $1, q.id, $3
		FROM product_questions q
		WHERE q.id = $2
		RETURNING id::text, user_id::text, answer, created_at::text
	`, userID, questionID, answer).Scan(
		&result.ID,
		&result.UserID,
		&result.Answer,
		&result.CreatedAt,
	)
	if err != nil {
		return nil, err
	}

	return result, nil
}

func (r *QARepository) ListByProduct(ctx context.Context, productID string, limit, offset int) ([]Question, error) {
	rows, err := r.pool.Query(ctx, `
		SELECT q.id::text, q.product_id::text, q.user_id::text,
			COALESCE(u.full_name, 'User'), q.question, q.created_at::text
		FROM product_questions q
		JOIN users u ON u.id = q.user_id
		WHERE q.product_id = $1
		ORDER BY q.created_at DESC
		LIMIT $2 OFFSET $3
	`, productID, limit, offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	result := make([]Question, 0)
	for rows.Next() {
		var item Question
		if err := rows.Scan(
			&item.ID,
			&item.ProductID,
			&item.UserID,
			&item.FullName,
			&item.Question,
			&item.CreatedAt,
		); err != nil {
			return nil, err
		}
		item.Answers = make([]Answer, 0)
		result = append(result, item)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	for i := range result {
		answers, err := r.ListAnswers(ctx, result[i].ID)
		if err != nil {
			return nil, err
		}
		result[i].Answers = answers
	}

	return result, nil
}

func (r *QARepository) ListAnswers(ctx context.Context, questionID string) ([]Answer, error) {
	rows, err := r.pool.Query(ctx, `
		SELECT a.id::text, a.user_id::text,
			COALESCE(u.full_name, 'User'), a.answer, a.created_at::text
		FROM product_answers a
		JOIN users u ON u.id = a.user_id
		WHERE a.question_id = $1
		ORDER BY a.created_at ASC
	`, questionID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	result := make([]Answer, 0)
	for rows.Next() {
		var item Answer
		if err := rows.Scan(
			&item.ID,
			&item.UserID,
			&item.FullName,
			&item.Answer,
			&item.CreatedAt,
		); err != nil {
			return nil, err
		}
		result = append(result, item)
	}

	return result, rows.Err()
}

func (r *QARepository) DeleteQuestion(ctx context.Context, userID, questionID string) error {
	_, err := r.pool.Exec(ctx, `
		DELETE FROM product_questions
		WHERE id = $1 AND user_id = $2
	`, questionID, userID)
	return err
}
