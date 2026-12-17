package scraper

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"strings"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type CacheInvalidator interface {
	DeletePrefix(ctx context.Context, prefix string) error
}

type Ingestion struct {
	db        *pgxpool.Pool
	publisher *Publisher
	cache     CacheInvalidator
}

func NewIngestion(
	db *pgxpool.Pool,
	publisher *Publisher,
	caches ...CacheInvalidator,
) *Ingestion {
	i := &Ingestion{db: db, publisher: publisher}
	if len(caches) > 0 {
		i.cache = caches[0]
	}
	return i
}

func invalidateCache(ctx context.Context, cache CacheInvalidator) error {
	if cache == nil {
		return nil
	}

	var errs []error
	for _, prefix := range []string{
		"fibonacci:catalog:",
		"fibonacci:search:",
	} {
		if err := cache.DeletePrefix(ctx, prefix); err != nil {
			errs = append(errs, fmt.Errorf("invalidate %s: %w", prefix, err))
		}
	}

	return errors.Join(errs...)
}

func (i *Ingestion) Save(ctx context.Context, item FeedProduct) error {
	if strings.TrimSpace(item.Title) == "" ||
		item.Price <= 0 ||
		strings.TrimSpace(item.ProductURL) == "" ||
		strings.TrimSpace(item.StoreSlug) == "" {
		return errors.New("invalid product feed item")
	}

	if item.Currency == "" {
		item.Currency = "KZT"
	}
	if item.Availability == "" {
		item.Availability = "unknown"
	}

	var storeID string
	err := i.db.QueryRow(ctx,
		`SELECT id FROM stores WHERE slug = $1 AND is_active = TRUE`,
		item.StoreSlug,
	).Scan(&storeID)
	if err != nil {
		return fmt.Errorf("store %q: %w", item.StoreSlug, err)
	}

	var categoryID *string
	if item.CategorySlug != "" {
		var id string
		err = i.db.QueryRow(ctx,
			`SELECT id FROM categories WHERE slug = $1`,
			item.CategorySlug,
		).Scan(&id)
		if err == nil {
			categoryID = &id
		} else if !errors.Is(err, pgx.ErrNoRows) {
			return err
		}
	}

	attributes, err := json.Marshal(item.Attributes)
	if err != nil {
		return err
	}
	if item.Attributes == nil {
		attributes = []byte("{}")
	}

	var productID string
	err = i.db.QueryRow(ctx, `
		SELECT id FROM products
		WHERE lower(title) = lower($1)
		AND lower(COALESCE(brand, '')) = lower($2)
		LIMIT 1
	`, item.Title, item.Brand).Scan(&productID)

	if errors.Is(err, pgx.ErrNoRows) {
		err = i.db.QueryRow(ctx, `
			INSERT INTO products (
				category_id, title, brand, model, description,
				image_url, attributes
			)
			VALUES ($1, $2, NULLIF($3, ''), NULLIF($4, ''),
			        NULLIF($5, ''), NULLIF($6, ''), $7::jsonb)
			RETURNING id
		`, categoryID, item.Title, item.Brand, item.Model,
			item.Description, item.ImageURL, attributes).Scan(&productID)
	}
	if err != nil {
		return fmt.Errorf("save product: %w", err)
	}

	var offerID string
	var oldPrice float64
	oldErr := i.db.QueryRow(ctx, `
		SELECT id, price
		FROM offers
		WHERE product_id = $1 AND store_id = $2
	`, productID, storeID).Scan(&offerID, &oldPrice)

	if oldErr != nil && !errors.Is(oldErr, pgx.ErrNoRows) {
		return oldErr
	}

	err = i.db.QueryRow(ctx, `
		INSERT INTO offers (
			product_id, store_id, price, currency,
			product_url, availability, last_checked_at
		)
		VALUES ($1, $2, $3, $4, $5, $6, NOW())
		ON CONFLICT (product_id, store_id)
		DO UPDATE SET
			price = EXCLUDED.price,
			currency = EXCLUDED.currency,
			product_url = EXCLUDED.product_url,
			availability = EXCLUDED.availability,
			last_checked_at = NOW(),
			updated_at = NOW()
		RETURNING id
	`, productID, storeID, item.Price, item.Currency,
		item.ProductURL, item.Availability).Scan(&offerID)
	if err != nil {
		return fmt.Errorf("save offer: %w", err)
	}

	if errors.Is(oldErr, pgx.ErrNoRows) || oldPrice != item.Price {
		_, err = i.db.Exec(ctx, `
			INSERT INTO price_history (offer_id, price)
			VALUES ($1, $2)
		`, offerID, item.Price)
		if err != nil {
			return fmt.Errorf("save price history: %w", err)
		}
	}

	if err := invalidateCache(ctx, i.cache); err != nil {
		log.Printf("cache invalidation warning: %v", err)
	}

	if i.publisher != nil {
		event := OfferEvent{
			StoreSlug:  item.StoreSlug,
			Product:    item.Title,
			Price:      item.Price,
			Currency:   item.Currency,
			ProductURL: item.ProductURL,
		}
		if err := i.publisher.Publish(ctx, event); err != nil {
			return fmt.Errorf("publish Kafka event: %w", err)
		}
	}

	return nil
}
