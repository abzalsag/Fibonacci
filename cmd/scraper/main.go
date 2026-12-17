package main

import (
	"context"
	"log"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"github.com/abzalsag/fibonacci/internal/config"
	"github.com/abzalsag/fibonacci/internal/platform/database"
	"github.com/abzalsag/fibonacci/internal/scraper"
	"github.com/joho/godotenv"
)

func main() {
	_ = godotenv.Load()

	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("config: %v", err)
	}

	ctx, stop := signal.NotifyContext(
		context.Background(), os.Interrupt, syscall.SIGTERM,
	)
	defer stop()

	pool, err := database.NewPostgres(ctx, cfg.Database)
	if err != nil {
		log.Fatalf("database: %v", err)
	}
	defer pool.Close()

	feeds := strings.Split(os.Getenv("SCRAPER_FEEDS"), ",")
	brokers := os.Getenv("KAFKA_BROKERS")
	if brokers == "" {
		brokers = "localhost:9093"
	}
	topic := os.Getenv("KAFKA_TOPIC")
	if topic == "" {
		topic = "fibonacci.offers"
	}

	var publisher *scraper.Publisher
	if os.Getenv("KAFKA_ENABLED") == "true" {
		publisher = scraper.NewPublisher(brokers, topic)
		defer publisher.Close()
	}

	client := scraper.NewFeedClient()
	ingestion := scraper.NewIngestion(pool, publisher)

	run := func() {
		for _, feedURL := range feeds {
			feedURL = strings.TrimSpace(feedURL)
			if feedURL == "" {
				continue
			}

			products, err := client.Fetch(ctx, feedURL)
			if err != nil {
				log.Printf("feed error %s: %v", feedURL, err)
				continue
			}

			success := 0
			for _, product := range products {
				if err := ingestion.Save(ctx, product); err != nil {
					log.Printf("product %q: %v", product.Title, err)
					continue
				}
				success++
			}
			log.Printf("feed processed: %d/%d products", success, len(products))
		}
	}

	run()

	ticker := time.NewTicker(15 * time.Minute)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			log.Println("Scraper stopped")
			return
		case <-ticker.C:
			run()
		}
	}
}
