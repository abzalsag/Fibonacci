package config

import (
	"fmt"
	"os"
	"strconv"
)

type Config struct {
	HTTPAddr  string
	JWTSecret string
	Database  DatabaseConfig
	Redis     RedisConfig
	MinIO     MinIOConfig
}

type DatabaseConfig struct {
	Host     string
	Port     string
	Name     string
	User     string
	Password string
	SSLMode  string
	MaxConns int32
	MinConns int32
}

type RedisConfig struct {
	Host     string
	Port     string
	Password string
	DB       int
}

type MinIOConfig struct {
	Endpoint  string
	AccessKey string
	SecretKey string
	Bucket    string
	UseSSL    bool
}

func Load() (Config, error) {
	maxConns, err := strconv.ParseInt(getEnv("POSTGRES_MAX_CONNS", "20"), 10, 32)
	if err != nil {
		return Config{}, fmt.Errorf("invalid POSTGRES_MAX_CONNS: %w", err)
	}

	minConns, err := strconv.ParseInt(getEnv("POSTGRES_MIN_CONNS", "2"), 10, 32)
	if err != nil {
		return Config{}, fmt.Errorf("invalid POSTGRES_MIN_CONNS: %w", err)
	}

	if minConns < 0 || maxConns < 1 || minConns > maxConns {
		return Config{}, fmt.Errorf("invalid database connection pool limits")
	}

	redisDB, err := strconv.Atoi(getEnv("REDIS_DB", "0"))
	if err != nil {
		return Config{}, fmt.Errorf("invalid REDIS_DB: %w", err)
	}

	minioUseSSL, err := strconv.ParseBool(getEnv("MINIO_USE_SSL", "false"))
	if err != nil {
		return Config{}, fmt.Errorf("invalid MINIO_USE_SSL: %w", err)
	}

	cfg := Config{
		HTTPAddr:  getEnv("HTTP_ADDR", ":8089"),
		JWTSecret: os.Getenv("JWT_SECRET"),
		Database: DatabaseConfig{
			Host:     getEnv("POSTGRES_HOST", "localhost"),
			Port:     getEnv("POSTGRES_PORT", "55433"),
			Name:     getEnv("POSTGRES_DB", "fibonacci"),
			User:     getEnv("POSTGRES_USER", "fibonacci"),
			Password: os.Getenv("POSTGRES_PASSWORD"),
			SSLMode:  getEnv("POSTGRES_SSLMODE", "disable"),
			MaxConns: int32(maxConns),
			MinConns: int32(minConns),
		},
		Redis: RedisConfig{
			Host:     getEnv("REDIS_HOST", "localhost"),
			Port:     getEnv("REDIS_PORT", "6381"),
			Password: os.Getenv("REDIS_PASSWORD"),
			DB:       redisDB,
		},
		MinIO: MinIOConfig{
			Endpoint:  getEnv("MINIO_ENDPOINT", "localhost:9002"),
			AccessKey: getEnv("MINIO_ACCESS_KEY", getEnv("MINIO_ROOT_USER", "")),
			SecretKey: getEnv("MINIO_SECRET_KEY", getEnv("MINIO_ROOT_PASSWORD", "")),
			Bucket:    getEnv("MINIO_BUCKET", "fibonacci"),
			UseSSL:    minioUseSSL,
		},
	}

	if cfg.Database.Password == "" {
		return Config{}, fmt.Errorf("POSTGRES_PASSWORD is required")
	}

	if len(cfg.JWTSecret) < 32 {
		return Config{}, fmt.Errorf("JWT_SECRET must contain at least 32 characters")
	}

	return cfg, nil
}

func getEnv(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}
