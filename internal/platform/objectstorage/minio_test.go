package objectstorage

import (
	"context"
	"strings"
	"testing"

	"github.com/abzalsag/fibonacci/internal/config"
)

func TestNewMinIORequiresCredentials(t *testing.T) {
	_, err := NewMinIO(context.Background(), config.MinIOConfig{
		Endpoint: "localhost:9002",
		Bucket:   "fibonacci",
	})
	if err == nil || !strings.Contains(err.Error(), "access key and secret key") {
		t.Fatalf("expected credentials validation error, got %v", err)
	}
}

func TestNewMinIORequiresBucket(t *testing.T) {
	_, err := NewMinIO(context.Background(), config.MinIOConfig{
		Endpoint:  "localhost:9002",
		AccessKey: "test",
		SecretKey: "test",
	})
	if err == nil || !strings.Contains(err.Error(), "bucket is required") {
		t.Fatalf("expected bucket validation error, got %v", err)
	}
}

func TestUploadRejectsInvalidClientAndKey(t *testing.T) {
	var client *Client
	err := client.Upload(context.Background(), "products/test.jpg", strings.NewReader("image"), 5, "image/jpeg")
	if err == nil {
		t.Fatal("expected nil client error")
	}

	client = &Client{bucket: "fibonacci"}
	for _, key := range []string{"", "/absolute.jpg", "../outside.jpg", "products/../outside.jpg"} {
		err := client.Upload(context.Background(), key, strings.NewReader("image"), 5, "image/jpeg")
		if err == nil {
			t.Errorf("expected invalid key error for %q", key)
		}
	}
}

func TestGetAndDeleteRejectInvalidClient(t *testing.T) {
	var client *Client

	if _, err := client.Get(context.Background(), "products/test.jpg"); err == nil {
		t.Fatal("expected Get to reject nil client")
	}
	if err := client.Delete(context.Background(), "products/test.jpg"); err == nil {
		t.Fatal("expected Delete to reject nil client")
	}
}
