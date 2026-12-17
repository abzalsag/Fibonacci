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
	redisplatform "github.com/abzalsag/fibonacci/internal/platform/redis"
	"github.com/abzalsag/fibonacci/internal/scraper"
	"github.com/joho/godotenv"
)

func main() {
	_ = godotenv.Load()

	mode := strings.ToLower(strings.TrimSpace(os.Getenv("SCRAPER_MODE")))
	if mode == "" {
		mode = "feed"
	}
	if mode != "mock" && mode != "feed" {
		log.Fatalf("unsupported SCRAPER_MODE: %s", mode)
	}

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

	var cache scraper.CacheInvalidator
	redisClient, redisErr := redisplatform.NewClient(cfg.Redis)
	if redisErr != nil {
		log.Printf("Redis unavailable; scraper will continue without cache invalidation: %v", redisErr)
	} else {
		defer redisClient.Close()
		cache = redisplatform.NewCache(redisClient)
	}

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

	ingestion := scraper.NewIngestion(pool, publisher, cache)
	client := scraper.NewFeedClient()
	mockGenerator := scraper.NewMockGenerator()
	feeds := strings.Split(os.Getenv("SCRAPER_FEEDS"), ",")

	run := func() {
		if mode == "mock" {
			items, err := mockGenerator.Generate(ctx)
			if err != nil {
				log.Printf("mock generation error: %v", err)
				return
			}

			success := 0
			for _, item := range items {
				if err := ingestion.Save(ctx, item); err != nil {
					log.Printf("mock product %q: %v", item.Title, err)
					continue
				}
				success++
			}

			log.Printf("mock scraping completed: %d/%d offers saved", success, len(items))
			return
		}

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

	log.Printf("Scraper started in %s mode", mode)
	run()

	if os.Getenv("SCRAPER_ONCE") == "true" {
		log.Println("One-time scraping completed")
		return
	}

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
