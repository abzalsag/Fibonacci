package productimages

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"image"
	_ "image/gif"
	_ "image/jpeg"
	_ "image/png"
	"io"
	"log"
	"net/http"

	"github.com/abzalsag/fibonacci/internal/repository/postgres"
	"github.com/jackc/pgx/v5"
)

const (
	maxImageSize = 5 << 20
	imageURLPath = "/api/v1/products/"
)

type ProductRepository interface {
	GetProductByID(context.Context, string) (*postgres.Product, error)
	UpdateProductImage(context.Context, string, string) error
}

type Storage interface {
	Upload(context.Context, string, io.Reader, int64, string) error
	Download(context.Context, string) (io.ReadCloser, string, error)
}

type CacheInvalidator interface {
	DeletePrefix(context.Context, string) error
}

type Handler struct {
	repo    ProductRepository
	storage Storage
	cache   CacheInvalidator
}

func NewHandler(repo ProductRepository, storage Storage, cache CacheInvalidator) *Handler {
	return &Handler{
		repo:    repo,
		storage: storage,
		cache:   cache,
	}
}

func RegisterRoutes(
	mux *http.ServeMux,
	handler *Handler,
	protected func(http.Handler) http.Handler,
) {
	mux.Handle(
		"POST /api/v1/products/{id}/image",
		protected(http.HandlerFunc(handler.Upload)),
	)
	mux.HandleFunc("GET /api/v1/products/{id}/image", handler.Get)
}

func (h *Handler) Upload(w http.ResponseWriter, r *http.Request) {
	productID := r.PathValue("id")
	if productID == "" {
		writeError(w, http.StatusBadRequest, "product id is required")
		return
	}

	r.Body = http.MaxBytesReader(w, r.Body, maxImageSize+(1<<20))
	if err := r.ParseMultipartForm(maxImageSize); err != nil {
		writeError(w, http.StatusBadRequest, "invalid multipart image upload or request too large")
		return
	}
	if r.MultipartForm != nil {
		defer r.MultipartForm.RemoveAll()
	}

	file, _, err := r.FormFile("image")
	if err != nil {
		writeError(w, http.StatusBadRequest, "image file is required")
		return
	}
	defer file.Close()

	data, err := io.ReadAll(io.LimitReader(file, maxImageSize+1))
	if err != nil {
		writeError(w, http.StatusBadRequest, "failed to read image")
		return
	}
	if len(data) == 0 || len(data) > maxImageSize {
		writeError(w, http.StatusBadRequest, "image must be between 1 byte and 5 MB")
		return
	}

	_, format, err := image.DecodeConfig(bytes.NewReader(data))
	if err != nil {
		writeError(w, http.StatusBadRequest, "unsupported or invalid image")
		return
	}

	contentTypes := map[string]string{
		"jpeg": "image/jpeg",
		"png":  "image/png",
		"gif":  "image/gif",
	}
	contentType, ok := contentTypes[format]
	if !ok {
		writeError(w, http.StatusBadRequest, "only JPEG, PNG and GIF images are supported")
		return
	}

	product, err := h.repo.GetProductByID(r.Context(), productID)
	if errors.Is(err, pgx.ErrNoRows) || (err == nil && product == nil) {
		writeError(w, http.StatusNotFound, "product not found")
		return
	}
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to load product")
		return
	}

	objectKey := "products/" + productID + "/image"
	if err := h.storage.Upload(
		r.Context(),
		objectKey,
		bytes.NewReader(data),
		int64(len(data)),
		contentType,
	); err != nil {
		log.Printf("product image upload failed: %v", err)
		writeError(w, http.StatusInternalServerError, "failed to store image")
		return
	}

	imageURL := imageURLPath + productID + "/image"
	if err := h.repo.UpdateProductImage(r.Context(), productID, imageURL); err != nil {
		log.Printf("product image database update failed: %v", err)
		writeError(w, http.StatusInternalServerError, "failed to update product image")
		return
	}

	if h.cache != nil {
		if err := h.cache.DeletePrefix(r.Context(), "fibonacci:catalog:"); err != nil {
			log.Printf("product image cache invalidation warning: %v", err)
		}
	}

	writeJSON(w, http.StatusOK, map[string]string{
		"product_id": productID,
		"image_url":  imageURL,
		"message":    "image uploaded",
	})
}

func (h *Handler) Get(w http.ResponseWriter, r *http.Request) {
	productID := r.PathValue("id")
	if productID == "" {
		writeError(w, http.StatusBadRequest, "product id is required")
		return
	}

	product, err := h.repo.GetProductByID(r.Context(), productID)
	if errors.Is(err, pgx.ErrNoRows) || (err == nil && product == nil) {
		writeError(w, http.StatusNotFound, "product not found")
		return
	}
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to load product")
		return
	}

	expectedURL := imageURLPath + productID + "/image"
	if product.ImageURL == nil || *product.ImageURL != expectedURL {
		writeError(w, http.StatusNotFound, "product image not found")
		return
	}

	objectKey := "products/" + productID + "/image"
	reader, contentType, err := h.storage.Download(r.Context(), objectKey)
	if err != nil {
		writeError(w, http.StatusNotFound, "product image not found")
		return
	}
	defer reader.Close()

	if contentType == "" {
		contentType = "application/octet-stream"
	}
	w.Header().Set("Content-Type", contentType)
	w.Header().Set("Cache-Control", "public, max-age=300")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.WriteHeader(http.StatusOK)
	if _, err := io.Copy(w, reader); err != nil {
		log.Printf("product image response failed: %v", err)
	}
}

func writeJSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(value)
}

func writeError(w http.ResponseWriter, status int, message string) {
	writeJSON(w, status, map[string]string{"error": message})
}
