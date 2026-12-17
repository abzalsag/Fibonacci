package reviews

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/abzalsag/fibonacci/internal/handler/http/middleware"
	"github.com/abzalsag/fibonacci/internal/repository/postgres"
	"github.com/abzalsag/fibonacci/internal/service"
	"github.com/golang-jwt/jwt/v5"
)

type reviewsRepoFake struct {
	err error
}

func (f *reviewsRepoFake) Create(ctx context.Context, userID, productID string, rating int, comment string) (*postgres.Review, error) {
	return nil, f.err
}

func (f *reviewsRepoFake) List(ctx context.Context, productID string, limit, offset int) ([]postgres.Review, error) {
	return []postgres.Review{}, f.err
}

func (f *reviewsRepoFake) Summary(ctx context.Context, productID string) (*postgres.ReviewSummary, error) {
	return nil, f.err
}

func (f *reviewsRepoFake) Delete(ctx context.Context, userID, reviewID string) error {
	return f.err
}

func newReviewsHandler(err error) *Handler {
	repo := &reviewsRepoFake{err: err}
	return NewHandler(service.NewReviewsService(repo))
}

func withReviewsAuth(handler http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		claims := jwt.RegisteredClaims{
			Subject:   "test-user",
			Issuer:    "fibonacci",
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(time.Hour)),
		}
		token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
		signed, _ := token.SignedString([]byte("test-secret"))

		r.Header.Set("Authorization", "Bearer "+signed)
		middleware.Authenticate("test-secret")(handler).ServeHTTP(w, r)
	}
}

func TestCreateUnauthorized(t *testing.T) {
	h := newReviewsHandler(nil)
	req := httptest.NewRequest(http.MethodPost, "/", strings.NewReader(`{"product_id":"p1","rating":5}`))
	rec := httptest.NewRecorder()

	h.Create(rec, req)

	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401, got %d", rec.Code)
	}
}

func TestCreateInvalidAndSuccess(t *testing.T) {
	tests := []struct {
		name string
		body string
		want int
	}{
		{"invalid json", `{`, http.StatusBadRequest},
		{"missing product", `{"rating":5}`, http.StatusBadRequest},
		{"invalid rating", `{"product_id":"p1","rating":8}`, http.StatusBadRequest},
		{"success", `{"product_id":"p1","rating":5,"comment":"good"}`, http.StatusCreated},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			h := newReviewsHandler(nil)
			req := httptest.NewRequest(http.MethodPost, "/", strings.NewReader(tt.body))
			rec := httptest.NewRecorder()

			withReviewsAuth(h.Create)(rec, req)

			if rec.Code != tt.want {
				t.Fatalf("expected %d, got %d: %s", tt.want, rec.Code, rec.Body.String())
			}
		})
	}
}

func TestListSuccess(t *testing.T) {
	h := newReviewsHandler(nil)
	req := httptest.NewRequest(http.MethodGet, "/products/p1/reviews?limit=10&offset=0", nil)
	req.SetPathValue("id", "p1")
	rec := httptest.NewRecorder()

	h.List(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", rec.Code, rec.Body.String())
	}
}

func TestListRepositoryError(t *testing.T) {
	h := newReviewsHandler(errors.New("database error"))
	req := httptest.NewRequest(http.MethodGet, "/products/p1/reviews", nil)
	req.SetPathValue("id", "p1")
	rec := httptest.NewRecorder()

	h.List(rec, req)

	if rec.Code != http.StatusInternalServerError {
		t.Fatalf("expected 500, got %d", rec.Code)
	}
}

func TestDeleteUnauthorized(t *testing.T) {
	h := newReviewsHandler(nil)
	req := httptest.NewRequest(http.MethodDelete, "/reviews/r1", nil)
	req.SetPathValue("id", "r1")
	rec := httptest.NewRecorder()

	h.Delete(rec, req)

	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401, got %d", rec.Code)
	}
}

func TestDeleteSuccess(t *testing.T) {
	h := newReviewsHandler(nil)
	req := httptest.NewRequest(http.MethodDelete, "/reviews/r1", nil)
	req.SetPathValue("id", "r1")
	rec := httptest.NewRecorder()

	withReviewsAuth(h.Delete)(rec, req)

	if rec.Code != http.StatusNoContent {
		t.Fatalf("expected 204, got %d: %s", rec.Code, rec.Body.String())
	}
}
