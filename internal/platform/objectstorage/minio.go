package objectstorage

import (
	"context"
	"fmt"
	"io"
	"strings"

	"github.com/abzalsag/fibonacci/internal/config"
	"github.com/minio/minio-go/v7"
	"github.com/minio/minio-go/v7/pkg/credentials"
)

type Client struct {
	client *minio.Client
	bucket string
}

func NewMinIO(ctx context.Context, cfg config.MinIOConfig) (*Client, error) {
	if strings.TrimSpace(cfg.Endpoint) == "" {
		return nil, fmt.Errorf("MinIO endpoint is required")
	}
	if strings.TrimSpace(cfg.AccessKey) == "" || strings.TrimSpace(cfg.SecretKey) == "" {
		return nil, fmt.Errorf("MinIO access key and secret key are required")
	}
	if strings.TrimSpace(cfg.Bucket) == "" {
		return nil, fmt.Errorf("MinIO bucket is required")
	}

	client, err := minio.New(cfg.Endpoint, &minio.Options{
		Creds:  credentials.NewStaticV4(cfg.AccessKey, cfg.SecretKey, ""),
		Secure: cfg.UseSSL,
	})
	if err != nil {
		return nil, fmt.Errorf("create MinIO client: %w", err)
	}

	exists, err := client.BucketExists(ctx, cfg.Bucket)
	if err != nil {
		return nil, fmt.Errorf("check MinIO bucket: %w", err)
	}
	if !exists {
		if err := client.MakeBucket(ctx, cfg.Bucket, minio.MakeBucketOptions{}); err != nil {
			return nil, fmt.Errorf("create MinIO bucket: %w", err)
		}
	}

	return &Client{
		client: client,
		bucket: cfg.Bucket,
	}, nil
}

func (c *Client) Upload(
	ctx context.Context,
	objectKey string,
	reader io.Reader,
	size int64,
	contentType string,
) error {
	if c == nil || c.client == nil {
		return fmt.Errorf("MinIO client is not initialized")
	}
	if strings.TrimSpace(objectKey) == "" || strings.HasPrefix(objectKey, "/") || strings.Contains(objectKey, "..") {
		return fmt.Errorf("invalid object key")
	}
	if reader == nil || size < 0 {
		return fmt.Errorf("invalid upload content")
	}
	if strings.TrimSpace(contentType) == "" {
		contentType = "application/octet-stream"
	}

	_, err := c.client.PutObject(ctx, c.bucket, objectKey, reader, size, minio.PutObjectOptions{
		ContentType: contentType,
	})
	if err != nil {
		return fmt.Errorf("upload object to MinIO: %w", err)
	}
	return nil
}

func (c *Client) Get(ctx context.Context, objectKey string) (*minio.Object, error) {
	if c == nil || c.client == nil {
		return nil, fmt.Errorf("MinIO client is not initialized")
	}
	if strings.TrimSpace(objectKey) == "" || strings.HasPrefix(objectKey, "/") || strings.Contains(objectKey, "..") {
		return nil, fmt.Errorf("invalid object key")
	}

	if _, err := c.client.StatObject(ctx, c.bucket, objectKey, minio.StatObjectOptions{}); err != nil {
		return nil, fmt.Errorf("find MinIO object: %w", err)
	}

	object, err := c.client.GetObject(ctx, c.bucket, objectKey, minio.GetObjectOptions{})
	if err != nil {
		return nil, fmt.Errorf("get MinIO object: %w", err)
	}
	return object, nil
}

func (c *Client) Download(ctx context.Context, objectKey string) (io.ReadCloser, string, error) {
	object, err := c.Get(ctx, objectKey)
	if err != nil {
		return nil, "", err
	}

	info, err := object.Stat()
	if err != nil {
		_ = object.Close()
		return nil, "", fmt.Errorf("stat MinIO object: %w", err)
	}

	return object, info.ContentType, nil
}

func (c *Client) Delete(ctx context.Context, objectKey string) error {
	if c == nil || c.client == nil {
		return fmt.Errorf("MinIO client is not initialized")
	}
	if strings.TrimSpace(objectKey) == "" || strings.HasPrefix(objectKey, "/") || strings.Contains(objectKey, "..") {
		return fmt.Errorf("invalid object key")
	}
	if err := c.client.RemoveObject(ctx, c.bucket, objectKey, minio.RemoveObjectOptions{}); err != nil {
		return fmt.Errorf("delete MinIO object: %w", err)
	}
	return nil
}

func (c *Client) Bucket() string {
	if c == nil {
		return ""
	}
	return c.bucket
}
