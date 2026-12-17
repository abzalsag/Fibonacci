package scraper

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"time"
)

type FeedClient struct {
	client *http.Client
}

func NewFeedClient() *FeedClient {
	return &FeedClient{
		client: &http.Client{Timeout: 30 * time.Second},
	}
}

func (f *FeedClient) Fetch(ctx context.Context, feedURL string) ([]FeedProduct, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, feedURL, nil)
	if err != nil {
		return nil, err
	}

	req.Header.Set("Accept", "application/json")
	req.Header.Set("User-Agent", "Fibonacci-Price-Aggregator/1.0")

	resp, err := f.client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("feed returned HTTP %d", resp.StatusCode)
	}

	var products []FeedProduct
	if err := json.NewDecoder(resp.Body).Decode(&products); err != nil {
		return nil, fmt.Errorf("decode feed: %w", err)
	}

	return products, nil
}
