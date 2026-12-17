package service

import (
	"context"
	"encoding/json"
	"time"
)

type Cache interface {
	Get(ctx context.Context, key string) ([]byte, error)
	Set(ctx context.Context, key string, value []byte, ttl time.Duration) error
	DeletePrefix(ctx context.Context, prefix string) error
}

func cacheRead[T any](ctx context.Context, cache Cache, key string) (T, bool) {
	var zero T
	if cache == nil {
		return zero, false
	}

	data, err := cache.Get(ctx, key)
	if err != nil {
		return zero, false
	}

	var value T
	if err := json.Unmarshal(data, &value); err != nil {
		return zero, false
	}

	return value, true
}

func cacheWrite[T any](ctx context.Context, cache Cache, key string, value T, ttl time.Duration) {
	if cache == nil {
		return
	}

	data, err := json.Marshal(value)
	if err != nil {
		return
	}

	_ = cache.Set(ctx, key, data, ttl)
}
