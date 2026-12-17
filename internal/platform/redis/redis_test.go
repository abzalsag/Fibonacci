package redis

import (
	"testing"

	"github.com/abzalsag/fibonacci/internal/config"
)

func TestNewClientReturnsErrorWhenRedisUnavailable(t *testing.T) {
	client, err := NewClient(config.RedisConfig{
		Host: "127.0.0.1",
		Port: "1",
		DB:   0,
	})
	if err == nil {
		if client != nil {
			_ = client.Close()
		}
		t.Fatal("expected Redis connection error")
	}
	if client != nil {
		_ = client.Close()
	}
}
