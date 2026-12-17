package scraper

import (
	"context"
	"errors"
	"reflect"
	"testing"
)

type recordingCacheInvalidator struct {
	prefixes []string
	failOn   string
}

func (c *recordingCacheInvalidator) DeletePrefix(_ context.Context, prefix string) error {
	c.prefixes = append(c.prefixes, prefix)
	if prefix == c.failOn {
		return errors.New("redis unavailable")
	}
	return nil
}

func TestInvalidateCacheDeletesCatalogAndSearch(t *testing.T) {
	cache := &recordingCacheInvalidator{}

	if err := invalidateCache(context.Background(), cache); err != nil {
		t.Fatalf("invalidateCache() error = %v", err)
	}

	want := []string{
		"fibonacci:catalog:",
		"fibonacci:search:",
	}
	if !reflect.DeepEqual(cache.prefixes, want) {
		t.Fatalf("deleted prefixes = %v, want %v", cache.prefixes, want)
	}
}

func TestInvalidateCacheReturnsErrors(t *testing.T) {
	cache := &recordingCacheInvalidator{
		failOn: "fibonacci:catalog:",
	}

	err := invalidateCache(context.Background(), cache)
	if err == nil {
		t.Fatal("expected invalidation error")
	}

	if len(cache.prefixes) != 2 {
		t.Fatalf("expected both prefixes to be attempted, got %v", cache.prefixes)
	}
}

func TestInvalidateCacheWithNilCache(t *testing.T) {
	if err := invalidateCache(context.Background(), nil); err != nil {
		t.Fatalf("nil cache should be ignored, got %v", err)
	}
}
