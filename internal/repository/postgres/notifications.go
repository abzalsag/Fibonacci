package postgres

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

type Notification struct {
	ID           string    `json:"id"`
	ProductID    string    `json:"product_id"`
	ProductTitle string    `json:"product_title"`
	CurrentPrice float64   `json:"current_price"`
	TargetPrice  float64   `json:"target_price"`
	CreatedAt    time.Time `json:"created_at"`
}

type NotificationsRepository struct {
	db *pgxpool.Pool
}

func NewNotificationsRepository(db *pgxpool.Pool) *NotificationsRepository {
	return &NotificationsRepository{db: db}
}

func (r *NotificationsRepository) List(
	ctx context.Context,
	userID string,
	limit int,
) ([]Notification, error) {
	rows, err := r.db.Query(ctx, `
		SELECT
			e.id,
			e.product_id,
			p.title,
			e.current_price,
			e.target_price,
			e.created_at
		FROM price_alert_events e
		JOIN price_alerts pa ON pa.id = e.alert_id
		JOIN products p ON p.id = e.product_id
		WHERE pa.user_id = $1
		ORDER BY e.created_at DESC
		LIMIT $2
	`, userID, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	items := make([]Notification, 0)
	for rows.Next() {
		var item Notification
		if err := rows.Scan(
			&item.ID,
			&item.ProductID,
			&item.ProductTitle,
			&item.CurrentPrice,
			&item.TargetPrice,
			&item.CreatedAt,
		); err != nil {
			return nil, err
		}
		items = append(items, item)
	}

	return items, rows.Err()
}
