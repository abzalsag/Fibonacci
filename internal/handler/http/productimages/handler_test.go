package productimages

import (
	"bytes"
	"context"
	"errors"
	"image"
	"image/color"
	"image/png"
	"io"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/abzalsag/fibonacci/internal/repository/postgres"
	"github.com/jackc/pgx/v5"
)

type testProductRepository struct {
	product    *postgres.Product
	getErr     error
	updateErr  error
	updatedID  string
	updatedURL string
}

func (r *testProductRepository) GetProductByID(_ context.Context, _ string) (*postgres.Product, error) {
	return r.product, r.getErr
}

func (r *testProductRepository) UpdateProductImage(_ context.Context, id, url string) error {
	r.updatedID = id
	r.updatedURL = url
	return r.updateErr
}

type testImageStorage struct {
	uploadedKey  string
	uploadedData []byte
	uploadedType string
	downloadData []byte
	downloadType string
	downloadErr  error
}

func (s *testImageStorage) Upload(_ context.Context, key string, reader io.Reader, _ int64, contentType string) error {
	data, err := io.ReadAll(reader)
	if err != nil {
		return err
	}
	s.uploadedKey = key
	s.uploadedData = data
	s.uploadedType = contentType
	return nil
}

func (s *testImageStorage) Download(_ context.Context, _ string) (io.ReadCloser, string, error) {
	if s.downloadErr != nil {
		return nil, "", s.downloadErr
	}
	return io.NopCloser(bytes.NewReader(s.downloadData)), s.downloadType, nil
}

type testCacheInvalidator struct {
	prefix string
	err    error
	calls  int
}

func (c *testCacheInvalidator) DeletePrefix(_ context.Context, prefix string) error {
	c.calls++
	c.prefix = prefix
	return c.err
}

func testPNG(t *testing.T) []byte {
	t.Helper()

	img := image.NewRGBA(image.Rect(0, 0, 2, 2))
	img.Set(0, 0, color.RGBA{R: 255, A: 255})

	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

func uploadRequest(t *testing.T, productID string, data []byte) *http.Request {
	t.Helper()

	var body bytes.Buffer
	writer := multipart.NewWriter(&body)

	part, err := writer.CreateFormFile("image", "test.png")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := part.Write(data); err != nil {
		t.Fatal(err)
	}
	if err := writer.Close(); err != nil {
		t.Fatal(err)
	}

	req := httptest.NewRequest(http.MethodPost, "/api/v1/products/"+productID+"/image", &body)
	req.Header.Set("Content-Type", writer.FormDataContentType())
	req.SetPathValue("id", productID)
	return req
}

func TestUploadSuccess(t *testing.T) {
	const productID = "product-123"

	repo := &testProductRepository{product: &postgres.Product{}}
	storage := &testImageStorage{}
	cache := &testCacheInvalidator{}
	handler := NewHandler(repo, storage, cache)

	req := uploadRequest(t, productID, testPNG(t))
	rec := httptest.NewRecorder()

	handler.Upload(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d: %s", rec.Code, rec.Body.String())
	}
	if storage.uploadedKey != "products/"+productID+"/image" {
		t.Fatalf("unexpected object key: %s", storage.uploadedKey)
	}
	if storage.uploadedType != "image/png" {
		t.Fatalf("unexpected content type: %s", storage.uploadedType)
	}
	if len(storage.uploadedData) == 0 {
		t.Fatal("expected uploaded image data")
	}
	if repo.updatedID != productID {
		t.Fatalf("unexpected updated product ID: %s", repo.updatedID)
	}
	if repo.updatedURL != imageURLPath+productID+"/image" {
		t.Fatalf("unexpected image URL: %s", repo.updatedURL)
	}
	if cache.calls != 1 || cache.prefix != "fibonacci:catalog:" {
		t.Fatalf("cache invalidation not called correctly: %+v", cache)
	}
}

func TestUploadRejectsInvalidImage(t *testing.T) {
	repo := &testProductRepository{product: &postgres.Product{}}
	storage := &testImageStorage{}
	handler := NewHandler(repo, storage, nil)

	req := uploadRequest(t, "product-123", []byte("not an image"))
	rec := httptest.NewRecorder()

	handler.Upload(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected status 400, got %d", rec.Code)
	}
	if storage.uploadedKey != "" {
		t.Fatal("invalid image must not be uploaded")
	}
}

func TestUploadRejectsOversizedImage(t *testing.T) {
	repo := &testProductRepository{product: &postgres.Product{}}
	storage := &testImageStorage{}
	handler := NewHandler(repo, storage, nil)

	req := uploadRequest(t, "product-123", bytes.Repeat([]byte("a"), maxImageSize+1))
	rec := httptest.NewRecorder()

	handler.Upload(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected status 400, got %d", rec.Code)
	}
	if storage.uploadedKey != "" {
		t.Fatal("oversized image must not be uploaded")
	}
}

func TestUploadReturnsNotFoundForMissingProduct(t *testing.T) {
	repo := &testProductRepository{getErr: pgx.ErrNoRows}
	storage := &testImageStorage{}
	handler := NewHandler(repo, storage, nil)

	req := uploadRequest(t, "missing-product", testPNG(t))
	rec := httptest.NewRecorder()

	handler.Upload(rec, req)

	if rec.Code != http.StatusNotFound {
		t.Fatalf("expected status 404, got %d", rec.Code)
	}
	if storage.uploadedKey != "" {
		t.Fatal("image must not be uploaded for missing product")
	}
}

func TestGetSuccess(t *testing.T) {
	const productID = "product-456"
	const expectedURL = imageURLPath + productID + "/image"

	data := testPNG(t)
	repo := &testProductRepository{
		product: &postgres.Product{ImageURL: &[]string{expectedURL}[0]},
	}
	storage := &testImageStorage{
		downloadData: data,
		downloadType: "image/png",
	}
	handler := NewHandler(repo, storage, nil)

	req := httptest.NewRequest(http.MethodGet, "/api/v1/products/"+productID+"/image", nil)
	req.SetPathValue("id", productID)
	rec := httptest.NewRecorder()

	handler.Get(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d: %s", rec.Code, rec.Body.String())
	}
	if rec.Header().Get("Content-Type") != "image/png" {
		t.Fatalf("unexpected content type: %s", rec.Header().Get("Content-Type"))
	}
	if rec.Header().Get("X-Content-Type-Options") != "nosniff" {
		t.Fatal("expected nosniff header")
	}
	if !bytes.Equal(rec.Body.Bytes(), data) {
		t.Fatal("downloaded image does not match stored image")
	}
}

func TestGetReturnsNotFoundWithoutImage(t *testing.T) {
	repo := &testProductRepository{product: &postgres.Product{}}
	storage := &testImageStorage{}
	handler := NewHandler(repo, storage, nil)

	req := httptest.NewRequest(http.MethodGet, "/api/v1/products/product-789/image", nil)
	req.SetPathValue("id", "product-789")
	rec := httptest.NewRecorder()

	handler.Get(rec, req)

	if rec.Code != http.StatusNotFound {
		t.Fatalf("expected status 404, got %d", rec.Code)
	}
	if storage.downloadData != nil {
		t.Fatal("storage should not be accessed when product has no image")
	}
}

func TestUploadReturnsNotFoundForNilProduct(t *testing.T) {
	repo := &testProductRepository{}
	storage := &testImageStorage{}
	handler := NewHandler(repo, storage, nil)

	req := uploadRequest(t, "missing-product", testPNG(t))
	rec := httptest.NewRecorder()

	handler.Upload(rec, req)

	if rec.Code != http.StatusNotFound {
		t.Fatalf("expected status 404, got %d", rec.Code)
	}
}

func TestGetHandlesStorageError(t *testing.T) {
	const productID = "product-999"
	imageURL := imageURLPath + productID + "/image"

	repo := &testProductRepository{
		product: &postgres.Product{ImageURL: &imageURL},
	}
	storage := &testImageStorage{downloadErr: errors.New("storage unavailable")}
	handler := NewHandler(repo, storage, nil)

	req := httptest.NewRequest(http.MethodGet, "/api/v1/products/"+productID+"/image", nil)
	req.SetPathValue("id", productID)
	rec := httptest.NewRecorder()

	handler.Get(rec, req)

	if rec.Code != http.StatusNotFound {
		t.Fatalf("expected status 404, got %d", rec.Code)
	}
}

func TestUploadCacheFailureDoesNotFailRequest(t *testing.T) {
	repo := &testProductRepository{product: &postgres.Product{}}
	storage := &testImageStorage{}
	cache := &testCacheInvalidator{err: errors.New("redis unavailable")}
	handler := NewHandler(repo, storage, cache)

	req := uploadRequest(t, "product-cache", testPNG(t))
	rec := httptest.NewRecorder()

	handler.Upload(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("cache failure should not fail upload; got %d: %s", rec.Code, strings.TrimSpace(rec.Body.String()))
	}
	if cache.calls != 1 {
		t.Fatalf("expected one cache invalidation attempt, got %d", cache.calls)
	}
}
