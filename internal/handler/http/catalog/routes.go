package catalog

import (
	"net/http"

	"github.com/abzalsag/fibonacci/internal/service"
)

func RegisterRoutes(mux *http.ServeMux, svc *service.CatalogService) {
	h := NewHandler(svc)
	mux.HandleFunc("GET /api/v1/categories", h.Categories)
	mux.HandleFunc("GET /api/v1/stores", h.Stores)
	mux.HandleFunc("GET /api/v1/products", h.Products)
	mux.HandleFunc("GET /api/v1/products/{id}", h.Product)
	mux.HandleFunc("GET /api/v1/products/{id}/offers", h.Offers)
}
