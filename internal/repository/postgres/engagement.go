package postgres

import (
	"context"
	"encoding/json"
	"errors"
	"strings"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

var ErrCouponUnavailable = errors.New("coupon unavailable")
var ErrCouponAlreadyUsed = errors.New("coupon already used")

type EngagementRepository struct {
	db *pgxpool.Pool
}

func NewEngagementRepository(db *pgxpool.Pool) *EngagementRepository {
	return &EngagementRepository{db: db}
}

type CouponRedemption struct {
	ID            string  `json:"id"`
	Code          string  `json:"code"`
	DiscountType  string  `json:"discount_type"`
	DiscountValue float64 `json:"discount_value"`
	RedeemedAt    string  `json:"redeemed_at"`
}

type UserPreferences struct {
	EmailNotifications      bool `json:"email_notifications"`
	PriceAlertNotifications bool `json:"price_alert_notifications"`
	ProductRecommendations  bool `json:"product_recommendations"`
}

type SavedSearch struct {
	ID        string          `json:"id"`
	Name      string          `json:"name"`
	Query     string          `json:"query"`
	Filters   json.RawMessage `json:"filters"`
	CreatedAt string          `json:"created_at"`
}

func (r *EngagementRepository) RedeemCoupon(ctx context.Context, userID, code string) (CouponRedemption, error) {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return CouponRedemption{}, err
	}
	defer tx.Rollback(ctx)

	var couponID string
	var result CouponRedemption

	err = tx.QueryRow(ctx, `
		SELECT id::text, discount_type, discount_value::float8
		FROM coupons
		WHERE UPPER(code) = UPPER($1)
		  AND is_active = TRUE
		  AND starts_at <= NOW()
		  AND (expires_at IS NULL OR expires_at > NOW())
		  AND (usage_limit IS NULL OR usage_count < usage_limit)
		FOR UPDATE
	`, code).Scan(&couponID, &result.DiscountType, &result.DiscountValue)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return result, ErrCouponUnavailable
		}
		return result, err
	}

	var exists bool
	err = tx.QueryRow(ctx, `
		SELECT EXISTS(
			SELECT 1 FROM coupon_redemptions
			WHERE coupon_id = $1::uuid AND user_id = $2::uuid
		)
	`, couponID, userID).Scan(&exists)
	if err != nil {
		return result, err
	}
	if exists {
		return result, ErrCouponAlreadyUsed
	}

	err = tx.QueryRow(ctx, `
		INSERT INTO coupon_redemptions(coupon_id, user_id)
		VALUES ($1::uuid, $2::uuid)
		RETURNING id::text, redeemed_at::text
	`, couponID, userID).Scan(&result.ID, &result.RedeemedAt)
	if err != nil {
		return result, err
	}

	_, err = tx.Exec(ctx, `
		UPDATE coupons
		SET usage_count = usage_count + 1
		WHERE id = $1::uuid
	`, couponID)
	if err != nil {
		return result, err
	}

	err = tx.QueryRow(ctx, `
		SELECT code FROM coupons WHERE id = $1::uuid
	`, couponID).Scan(&result.Code)
	if err != nil {
		return result, err
	}

	if err := tx.Commit(ctx); err != nil {
		return result, err
	}
	return result, nil
}

func (r *EngagementRepository) Preferences(ctx context.Context, userID string) (UserPreferences, error) {
	var result UserPreferences
	err := r.db.QueryRow(ctx, `
		SELECT email_notifications, price_alert_notifications,
		       product_recommendations
		FROM user_preferences
		WHERE user_id = $1::uuid
	`, userID).Scan(
		&result.EmailNotifications,
		&result.PriceAlertNotifications,
		&result.ProductRecommendations,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return UserPreferences{
			EmailNotifications:      true,
			PriceAlertNotifications: true,
			ProductRecommendations:  true,
		}, nil
	}
	return result, err
}

func (r *EngagementRepository) UpdatePreferences(ctx context.Context, userID string, preferences UserPreferences) error {
	_, err := r.db.Exec(ctx, `
		INSERT INTO user_preferences(
			user_id, email_notifications,
			price_alert_notifications, product_recommendations
		)
		VALUES ($1::uuid, $2, $3, $4)
		ON CONFLICT(user_id) DO UPDATE SET
			email_notifications = EXCLUDED.email_notifications,
			price_alert_notifications = EXCLUDED.price_alert_notifications,
			product_recommendations = EXCLUDED.product_recommendations,
			updated_at = NOW()
	`, userID, preferences.EmailNotifications,
		preferences.PriceAlertNotifications,
		preferences.ProductRecommendations)
	return err
}

func (r *EngagementRepository) CreateSavedSearch(
	ctx context.Context, userID, name, query string, filters json.RawMessage,
) (SavedSearch, error) {
	if len(filters) == 0 {
		filters = json.RawMessage(`{}`)
	}
	var result SavedSearch
	err := r.db.QueryRow(ctx, `
		INSERT INTO saved_searches(user_id, name, query, filters)
		VALUES ($1::uuid, $2, $3, $4::jsonb)
		RETURNING id::text, name, query, filters, created_at::text
	`, userID, name, query, filters).Scan(
		&result.ID, &result.Name, &result.Query,
		&result.Filters, &result.CreatedAt,
	)
	return result, err
}

func (r *EngagementRepository) ListSavedSearches(ctx context.Context, userID string) ([]SavedSearch, error) {
	rows, err := r.db.Query(ctx, `
		SELECT id::text, name, query, filters, created_at::text
		FROM saved_searches
		WHERE user_id = $1::uuid
		ORDER BY created_at DESC
	`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	items := make([]SavedSearch, 0)
	for rows.Next() {
		var item SavedSearch
		if err := rows.Scan(
			&item.ID, &item.Name, &item.Query,
			&item.Filters, &item.CreatedAt,
		); err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	return items, rows.Err()
}

func (r *EngagementRepository) DeleteSavedSearch(ctx context.Context, userID, id string) (bool, error) {
	tag, err := r.db.Exec(ctx, `
		DELETE FROM saved_searches
		WHERE id = $1::uuid AND user_id = $2::uuid
	`, id, userID)
	if err != nil {
		return false, err
	}
	return tag.RowsAffected() > 0, nil
}

func NormalizeSearchName(name string) string {
	return strings.TrimSpace(name)
}
