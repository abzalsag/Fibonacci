package config

import (
	"strings"
	"testing"
)

func setValidEnv(t *testing.T) {
	t.Helper()
	values := map[string]string{
		"HTTP_ADDR":          ":8099",
		"JWT_SECRET":         strings.Repeat("x", 32),
		"POSTGRES_HOST":      "localhost",
		"POSTGRES_PORT":      "55433",
		"POSTGRES_DB":        "fibonacci_test",
		"POSTGRES_USER":      "tester",
		"POSTGRES_PASSWORD":  "test-password",
		"POSTGRES_SSLMODE":   "disable",
		"POSTGRES_MAX_CONNS": "20",
		"POSTGRES_MIN_CONNS": "2",
		"REDIS_HOST":         "localhost",
		"REDIS_PORT":         "6381",
		"REDIS_PASSWORD":     "",
		"REDIS_DB":           "0",
	}
	for key, value := range values {
		t.Setenv(key, value)
	}
}

func TestLoadDefaultsAndEnvironment(t *testing.T) {
	setValidEnv(t)
	cfg, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	if cfg.HTTPAddr != ":8099" || cfg.Database.Port != "55433" ||
		cfg.Database.MaxConns != 20 || cfg.Database.MinConns != 2 ||
		cfg.Redis.DB != 0 {
		t.Fatalf("unexpected config: %#v", cfg)
	}
}

func TestLoadRejectsInvalidPoolLimits(t *testing.T) {
	tests := []struct {
		name string
		max  string
		min  string
	}{
		{"invalid max", "abc", "2"},
		{"invalid min", "20", "abc"},
		{"zero max", "0", "0"},
		{"negative min", "20", "-1"},
		{"min exceeds max", "2", "3"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			setValidEnv(t)
			t.Setenv("POSTGRES_MAX_CONNS", tc.max)
			t.Setenv("POSTGRES_MIN_CONNS", tc.min)
			if _, err := Load(); err == nil {
				t.Fatal("expected error")
			}
		})
	}
}

func TestLoadRejectsInvalidRedisDB(t *testing.T) {
	setValidEnv(t)
	t.Setenv("REDIS_DB", "invalid")
	if _, err := Load(); err == nil {
		t.Fatal("expected invalid REDIS_DB error")
	}
}

func TestLoadRequiresDatabasePassword(t *testing.T) {
	setValidEnv(t)
	t.Setenv("POSTGRES_PASSWORD", "")
	if _, err := Load(); err == nil || !strings.Contains(err.Error(), "POSTGRES_PASSWORD") {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestLoadRequiresJWTSecret(t *testing.T) {
	setValidEnv(t)
	t.Setenv("JWT_SECRET", "short")
	if _, err := Load(); err == nil || !strings.Contains(err.Error(), "JWT_SECRET") {
		t.Fatalf("unexpected error: %v", err)
	}
}
