package main

import (
	"context"
	"log"
	"os"
	"os/signal"
	"strings"
	"syscall"

	"github.com/abzalsag/fibonacci/internal/config"
	"github.com/abzalsag/fibonacci/internal/platform/database"
	"github.com/abzalsag/fibonacci/internal/worker"
	"github.com/joho/godotenv"
)

func main() {
	_ = godotenv.Load()

	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("config error: %v", err)
	}

	brokers := strings.TrimSpace(os.Getenv("KAFKA_BROKERS"))
	if brokers == "" {
		brokers = "localhost:9093"
	}

	topic := strings.TrimSpace(os.Getenv("KAFKA_TOPIC"))
	if topic == "" {
		topic = "fibonacci.offers"
	}

	groupID := strings.TrimSpace(os.Getenv("KAFKA_CONSUMER_GROUP"))
	if groupID == "" {
		groupID = "fibonacci-price-alerts"
	}

	ctx, stop := signal.NotifyContext(
		context.Background(),
		os.Interrupt,
		syscall.SIGTERM,
	)
	defer stop()

	pool, err := database.NewPostgres(ctx, cfg.Database)
	if err != nil {
		log.Fatalf("database connection error: %v", err)
	}
	defer pool.Close()

	priceWorker := worker.NewPriceAlertWorker(
		pool,
		brokers,
		topic,
		groupID,
	)

	log.Printf("Kafka brokers: %s", brokers)
	log.Printf("Kafka topic: %s", topic)

	if err := priceWorker.Start(ctx); err != nil {
		log.Fatalf("worker stopped: %v", err)
	}
}
