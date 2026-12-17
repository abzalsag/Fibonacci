package worker

import (
	"context"
	"fmt"
	"os"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

func newWorkerIntegrationPool(t *testing.T) *pgxpool.Pool {
	t.Helper()

	databaseURL := os.Getenv("FIBONACCI_TEST_DATABASE_URL")
	if databaseURL == "" {
		t.Fatal("FIBONACCI_TEST_DATABASE_URL is required")
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	pool, err := pgxpool.New(ctx, databaseURL)
	if err != nil {
		t.Fatalf("create test database pool: %v", err)
	}

	if err := pool.Ping(ctx); err != nil {
		pool.Close()
		t.Fatalf("ping test database: %v", err)
	}

	t.Cleanup(pool.Close)
	return pool
}

func TestPriceAlertWorkerIntegration_RespectsPreferences(t *testing.T) {
	pool := newWorkerIntegrationPool(t)

	tests := []struct {
		name             string
		createPreference bool
		notifications    bool
		wantEvents       int
	}{
		{
			name:       "default preferences allow notifications",
			wantEvents: 1,
		},
		{
			name:             "disabled notifications are skipped",
			createPreference: true,
			notifications:    false,
			wantEvents:       0,
		},
		{
			name:             "enabled notifications create event",
			createPreference: true,
			notifications:    true,
			wantEvents:       1,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctx := context.Background()
			suffix := fmt.Sprintf("%d", time.Now().UnixNano())

			var userID, productID, storeID string
			email := "worker-" + suffix + "@example.test"
			storeSlug := "worker-" + suffix
			productTitle := "Worker Test Product " + suffix

			err := pool.QueryRow(ctx, `
				INSERT INTO users(email, password_hash, full_name)
				VALUES ($1, 'test-hash', 'Worker Test User')
				RETURNING id::text
			`, email).Scan(&userID)
			if err != nil {
				t.Fatalf("create user: %v", err)
			}

			t.Cleanup(func() {
				_, _ = pool.Exec(context.Background(),
					"DELETE FROM users WHERE id = $1", userID)
			})

			err = pool.QueryRow(ctx, `
				INSERT INTO products(title, brand, model)
				VALUES ($1, 'TestBrand', $2)
				RETURNING id::text
			`, productTitle, suffix).Scan(&productID)
			if err != nil {
				t.Fatalf("create product: %v", err)
			}

			t.Cleanup(func() {
				_, _ = pool.Exec(context.Background(),
					"DELETE FROM products WHERE id = $1", productID)
			})

			err = pool.QueryRow(ctx, `
				INSERT INTO stores(name, slug)
				VALUES ('Worker Test Store', $1)
				RETURNING id::text
			`, storeSlug).Scan(&storeID)
			if err != nil {
				t.Fatalf("create store: %v", err)
			}

			t.Cleanup(func() {
				_, _ = pool.Exec(context.Background(),
					"DELETE FROM stores WHERE id = $1", storeID)
			})

			_, err = pool.Exec(ctx, `
				INSERT INTO offers(product_id, store_id, price, currency, product_url)
				VALUES ($1, $2, 85000, 'KZT', 'https://example.test/product')
			`, productID, storeID)
			if err != nil {
				t.Fatalf("create offer: %v", err)
			}

			_, err = pool.Exec(ctx, `
				INSERT INTO price_alerts(user_id, product_id, target_price)
				VALUES ($1, $2, 90000)
			`, userID, productID)
			if err != nil {
				t.Fatalf("create price alert: %v", err)
			}

			if tt.createPreference {
				_, err = pool.Exec(ctx, `
					INSERT INTO user_preferences(
						user_id, price_alert_notifications
					)
					VALUES ($1, $2)
				`, userID, tt.notifications)
				if err != nil {
					t.Fatalf("create user preferences: %v", err)
				}
			}

			worker := &PriceAlertWorker{db: pool}

			err = worker.process(ctx, OfferEvent{
				StoreSlug: storeSlug,
				Product:   productTitle,
				Price:     85000,
				Currency:  "KZT",
			})
			if err != nil {
				t.Fatalf("process offer event: %v", err)
			}

			var eventCount int
			err = pool.QueryRow(ctx, `
				SELECT COUNT(*)
				FROM price_alert_events
				WHERE product_id = $1
			`, productID).Scan(&eventCount)
			if err != nil {
				t.Fatalf("count price alert events: %v", err)
			}

			if eventCount != tt.wantEvents {
				t.Errorf("event count = %d, want %d",
					eventCount, tt.wantEvents)
			}
		})
	}
}
