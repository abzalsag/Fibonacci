package worker

import (
	"context"
	"fmt"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/abzalsag/fibonacci/internal/scraper"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/segmentio/kafka-go"
)

func TestKafkaIntegration_ScraperToWorkerToPostgres(t *testing.T) {
	databaseURL := os.Getenv("FIBONACCI_TEST_DATABASE_URL")
	brokers := os.Getenv("FIBONACCI_KAFKA_TEST_BROKERS")

	if databaseURL == "" || brokers == "" {
		t.Skip("FIBONACCI_TEST_DATABASE_URL and FIBONACCI_KAFKA_TEST_BROKERS are required")
	}

	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	pool, err := pgxpool.New(ctx, databaseURL)
	if err != nil {
		t.Fatalf("create database pool: %v", err)
	}
	defer pool.Close()

	if err := pool.Ping(ctx); err != nil {
		t.Fatalf("ping database: %v", err)
	}

	suffix := fmt.Sprintf("%d", time.Now().UnixNano())
	storeSlug := "kafka-test-" + suffix
	productTitle := "Kafka Integration Product " + suffix
	email := "kafka-" + suffix + "@example.test"
	topic := "fibonacci.integration." + suffix
	groupID := "fibonacci-integration-" + suffix

	brokerConn, err := kafka.Dial("tcp", brokers)
	if err != nil {
		t.Fatalf("connect to Kafka broker: %v", err)
	}

	err = brokerConn.CreateTopics(kafka.TopicConfig{
		Topic:             topic,
		NumPartitions:     1,
		ReplicationFactor: 1,
	})
	closeErr := brokerConn.Close()
	if err != nil {
		t.Fatalf("create Kafka topic: %v", err)
	}
	if closeErr != nil {
		t.Fatalf("close Kafka broker connection: %v", closeErr)
	}

	var userID, productID, storeID string

	err = pool.QueryRow(ctx, `
		INSERT INTO users(email, password_hash, full_name)
		VALUES ($1, 'test-hash', 'Kafka Integration User')
		RETURNING id::text
	`, email).Scan(&userID)
	if err != nil {
		t.Fatalf("create user: %v", err)
	}

	t.Cleanup(func() {
		_, _ = pool.Exec(context.Background(), "DELETE FROM users WHERE id = $1", userID)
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
		_, _ = pool.Exec(context.Background(), "DELETE FROM products WHERE id = $1", productID)
	})

	err = pool.QueryRow(ctx, `
		INSERT INTO stores(name, slug)
		VALUES ('Kafka Integration Store', $1)
		RETURNING id::text
	`, storeSlug).Scan(&storeID)
	if err != nil {
		t.Fatalf("create store: %v", err)
	}

	t.Cleanup(func() {
		_, _ = pool.Exec(context.Background(), "DELETE FROM stores WHERE id = $1", storeID)
	})

	_, err = pool.Exec(ctx, `
		INSERT INTO offers(product_id, store_id, price, currency, product_url)
		VALUES ($1, $2, 85000, 'KZT', 'https://example.test/kafka-product')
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

	invalidWriter := &kafka.Writer{
		Addr:         kafka.TCP(strings.Split(brokers, ",")...),
		Topic:        topic,
		Balancer:     &kafka.LeastBytes{},
		RequiredAcks: kafka.RequireOne,
		Async:        false,
	}

	err = invalidWriter.WriteMessages(ctx,
		kafka.Message{Key: []byte("invalid-json"), Value: []byte(`{"store_slug":`)},
		kafka.Message{Key: []byte("missing-fields"), Value: []byte(`{"price":85000}`)},
	)
	if err != nil {
		_ = invalidWriter.Close()
		t.Fatalf("publish invalid Kafka events: %v", err)
	}
	if err := invalidWriter.Close(); err != nil {
		t.Fatalf("close invalid-event writer: %v", err)
	}

	publisher := scraper.NewPublisher(brokers, topic)
	event := scraper.OfferEvent{
		StoreSlug:  storeSlug,
		Product:    productTitle,
		Price:      85000,
		Currency:   "KZT",
		ProductURL: "https://example.test/kafka-product",
	}

	for i := 0; i < 2; i++ {
		if err := publisher.Publish(ctx, event); err != nil {
			_ = publisher.Close()
			t.Fatalf("publish duplicate event %d: %v", i+1, err)
		}
	}

	event.Price = 84000
	if err := publisher.Publish(ctx, event); err != nil {
		_ = publisher.Close()
		t.Fatalf("publish changed-price event: %v", err)
	}

	if err := publisher.Close(); err != nil {
		t.Fatalf("close Kafka publisher: %v", err)
	}

	worker := NewPriceAlertWorker(pool, brokers, topic, groupID)

	workerCtx, stopWorker := context.WithCancel(ctx)
	workerDone := make(chan error, 1)

	go func() {
		workerDone <- worker.Start(workerCtx)
	}()

	defer func() {
		stopWorker()
		select {
		case err := <-workerDone:
			if err != nil {
				t.Errorf("worker stopped with error: %v", err)
			}
		case <-time.After(15 * time.Second):
			t.Error("worker did not stop after cancellation")
		}
	}()

	ticker := time.NewTicker(50 * time.Millisecond)
	defer ticker.Stop()

	for {
		var count int
		err = pool.QueryRow(ctx, `
			SELECT COUNT(*)
			FROM price_alert_events
			WHERE product_id = $1
		`, productID).Scan(&count)
		if err != nil {
			t.Fatalf("query price alert events: %v", err)
		}

		if count == 2 {
			var low, original int
			err = pool.QueryRow(ctx, `
				SELECT
					COUNT(*) FILTER (WHERE current_price = 84000),
					COUNT(*) FILTER (WHERE current_price = 85000)
				FROM price_alert_events
				WHERE product_id = $1
			`, productID).Scan(&low, &original)
			if err != nil {
				t.Fatalf("verify price event counts: %v", err)
			}
			if low != 1 || original != 1 {
				t.Fatalf("expected one event per price; 84000=%d, 85000=%d", low, original)
			}
			break
		}

		select {
		case <-ctx.Done():
			t.Fatalf("Kafka event was not processed: %v", ctx.Err())
		case <-ticker.C:
		}
	}
}
