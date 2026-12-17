package scraper

import (
	"context"
	"encoding/json"
	"strings"

	"github.com/segmentio/kafka-go"
)

type Publisher struct {
	writer *kafka.Writer
}

func NewPublisher(brokers, topic string) *Publisher {
	addresses := strings.Split(brokers, ",")
	return &Publisher{
		writer: &kafka.Writer{
			Addr:         kafka.TCP(addresses...),
			Topic:        topic,
			Balancer:     &kafka.LeastBytes{},
			RequiredAcks: kafka.RequireOne,
			Async:        false,
		},
	}
}

func (p *Publisher) Publish(ctx context.Context, event OfferEvent) error {
	payload, err := json.Marshal(event)
	if err != nil {
		return err
	}

	return p.writer.WriteMessages(ctx, kafka.Message{
		Key:   []byte(event.StoreSlug + ":" + event.Product),
		Value: payload,
	})
}

func (p *Publisher) Close() error {
	return p.writer.Close()
}
