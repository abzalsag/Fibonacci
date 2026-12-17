package worker

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"strings"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/segmentio/kafka-go"
)

type OfferEvent struct {
	StoreSlug  string  `json:"store_slug"`
	Product    string  `json:"product"`
	Price      float64 `json:"price"`
	Currency   string  `json:"currency"`
	ProductURL string  `json:"product_url"`
}

type PriceAlertWorker struct {
	db     *pgxpool.Pool
	reader *kafka.Reader
}

func NewPriceAlertWorker(
	db *pgxpool.Pool,
	brokers string,
	topic string,
	groupID string,
) *PriceAlertWorker {
	addresses := strings.Split(brokers, ",")

	reader := kafka.NewReader(kafka.ReaderConfig{
		Brokers:        addresses,
		Topic:          topic,
		GroupID:        groupID,
		MinBytes:       1,
		MaxBytes:       10e6,
		CommitInterval: 0,
	})

	return &PriceAlertWorker{
		db:     db,
		reader: reader,
	}
}

func (w *PriceAlertWorker) Start(ctx context.Context) error {
	defer w.reader.Close()

	log.Println("Price Alert Worker started")

	for {
		message, err := w.reader.FetchMessage(ctx)
		if err != nil {
			if ctx.Err() != nil {
				return nil
			}
			return fmt.Errorf("fetch Kafka message: %w", err)
		}

		var event OfferEvent
		if err := json.Unmarshal(message.Value, &event); err != nil {
			log.Printf("invalid Kafka event: %v", err)
			if commitErr := w.reader.CommitMessages(ctx, message); commitErr != nil {
				return fmt.Errorf("commit invalid message: %w", commitErr)
			}
			continue
		}

		if event.Price <= 0 || event.Product == "" || event.StoreSlug == "" {
			log.Println("invalid offer event: required fields are missing")
			if err := w.reader.CommitMessages(ctx, message); err != nil {
				return err
			}
			continue
		}

		if err := w.process(ctx, event); err != nil {
			return fmt.Errorf("process offer event: %w", err)
		}

		if err := w.reader.CommitMessages(ctx, message); err != nil {
			return fmt.Errorf("commit Kafka message: %w", err)
		}
	}
}

func (w *PriceAlertWorker) process(ctx context.Context, event OfferEvent) error {
	tag, err := w.db.Exec(ctx, `
		INSERT INTO price_alert_events (
			alert_id,
			product_id,
			current_price,
			target_price
		)
		SELECT
			pa.id,
			p.id,
			$1,
			pa.target_price
		FROM products p
		JOIN stores s ON s.slug = $2
		JOIN offers o ON o.product_id = p.id AND o.store_id = s.id
		JOIN price_alerts pa ON pa.product_id = p.id
		WHERE lower(p.title) = lower($3)
		  AND pa.is_active = TRUE
		  AND $1 <= pa.target_price
		ON CONFLICT (alert_id, current_price) DO NOTHING
	`, event.Price, event.StoreSlug, event.Product)
	if err != nil {
		return err
	}

	if tag.RowsAffected() > 0 {
		log.Printf(
			"price alert triggered: product=%q price=%.2f",
			event.Product,
			event.Price,
		)
	}

	return nil
}
