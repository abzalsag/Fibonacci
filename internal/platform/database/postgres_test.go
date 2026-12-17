package database

import (
	"context"
	"testing"

	"github.com/abzalsag/fibonacci/internal/config"
)

func TestNewPostgresRejectsInvalidPort(t *testing.T) {
	_, err := NewPostgres(context.Background(), config.DatabaseConfig{
		Host:     "localhost",
		Port:     "not-a-port",
		Name:     "fibonacci",
		User:     "tester",
		Password: "test",
		SSLMode:  "disable",
		MaxConns: 5,
		MinConns: 1,
	})
	if err == nil {
		t.Fatal("expected invalid port error")
	}
}
