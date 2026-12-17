package objectstorage

import (
	"context"
	"io"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/abzalsag/fibonacci/internal/config"
)

func TestMinIOIntegrationUploadGetDelete(t *testing.T) {
	if os.Getenv("MINIO_INTEGRATION") != "true" {
		t.Skip("set MINIO_INTEGRATION=true to run")
	}

	cfg := config.MinIOConfig{
		Endpoint:  os.Getenv("MINIO_ENDPOINT"),
		AccessKey: os.Getenv("MINIO_ACCESS_KEY"),
		SecretKey: os.Getenv("MINIO_SECRET_KEY"),
		Bucket:    os.Getenv("MINIO_BUCKET"),
		UseSSL:    false,
	}

	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()

	storage, err := NewMinIO(ctx, cfg)
	if err != nil {
		t.Fatalf("initialize MinIO: %v", err)
	}

	key := "integration-tests/" + time.Now().UTC().Format("20060102T150405.000000000") + ".txt"
	const content = "Fibonacci MinIO integration test"

	if err := storage.Upload(ctx, key, strings.NewReader(content), int64(len(content)), "text/plain"); err != nil {
		t.Fatalf("upload: %v", err)
	}

	object, err := storage.Get(ctx, key)
	if err != nil {
		t.Fatalf("get: %v", err)
	}
	defer object.Close()

	actual, err := io.ReadAll(object)
	if err != nil {
		t.Fatalf("read object: %v", err)
	}
	if string(actual) != content {
		t.Fatalf("content mismatch: got %q, want %q", actual, content)
	}

	if err := storage.Delete(ctx, key); err != nil {
		t.Fatalf("delete: %v", err)
	}

	t.Logf("MinIO upload/get/delete passed; bucket=%s", storage.Bucket())
}
