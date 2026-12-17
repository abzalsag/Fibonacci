package recommendations

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"

	"github.com/abzalsag/fibonacci/internal/handler/http/middleware"
	"github.com/abzalsag/fibonacci/internal/repository/postgres"
	"github.com/abzalsag/fibonacci/internal/service"
)

const recommendationsTestSecret = "test-secret"

type recommendationsHandlerRepoFake struct {
	userID string
	limit  int
	err    error
}

func (f *recommendationsHandlerRepoFake) List(ctx context.Context, userID string, limit int) ([]postgres.Recommendation, error) {
	f.userID = userID
	f.limit = limit
	return []postgres.Recommendation{}, f.err
}

func recommendationsAuthRequest(method, target string, handler http.Handler) *httptest.ResponseRecorder {
	claims := jwt.RegisteredClaims{
		Subject:   "test-user",
		Issuer:    "fibonacci",
		ExpiresAt: jwt.NewNumericDate(time.Now().Add(time.Hour)),
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	signed, err := token.SignedString([]byte(recommendationsTestSecret))
	if err != nil {
		panic(err)
	}

	req := httptest.NewRequest(method, target, nil)
	req.Header.Set("Authorization", "Bearer "+signed)
	rec := httptest.NewRecorder()

	middleware.Authenticate(recommendationsTestSecret)(handler).ServeHTTP(rec, req)
	return rec
}

func TestRecommendationsHandlerUnauthorized(t *testing.T) {
	repo := &recommendationsHandlerRepoFake{}
	handler := NewHandler(service.NewRecommendationsService(repo))

	req := httptest.NewRequest(http.MethodGet, "/api/v1/recommendations", nil)
	rec := httptest.NewRecorder()
	handler.List(rec, req)

	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusUnauthorized)
	}
}

func TestRecommendationsHandlerSuccess(t *testing.T) {
	repo := &recommendationsHandlerRepoFake{}
	handler := NewHandler(service.NewRecommendationsService(repo))

	rec := recommendationsAuthRequest(
		http.MethodGet,
		"/api/v1/recommendations?limit=20",
		http.HandlerFunc(handler.List),
	)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d; body: %s", rec.Code, http.StatusOK, rec.Body.String())
	}
	if repo.userID != "test-user" {
		t.Fatalf("userID = %q, want test-user", repo.userID)
	}
	if repo.limit != 20 {
		t.Fatalf("limit = %d, want 20", repo.limit)
	}
}

func TestRecommendationsHandlerInvalidLimit(t *testing.T) {
	repo := &recommendationsHandlerRepoFake{}
	handler := NewHandler(service.NewRecommendationsService(repo))

	for _, target := range []string{
		"/api/v1/recommendations?limit=abc",
		"/api/v1/recommendations?limit=0",
		"/api/v1/recommendations?limit=-1",
	} {
		rec := recommendationsAuthRequest(
			http.MethodGet,
			target,
			http.HandlerFunc(handler.List),
		)
		if rec.Code != http.StatusBadRequest {
			t.Errorf("%s: status = %d, want %d", target, rec.Code, http.StatusBadRequest)
		}
	}
}

func TestRecommendationsHandlerRepositoryError(t *testing.T) {
	repo := &recommendationsHandlerRepoFake{
		err: context.DeadlineExceeded,
	}
	handler := NewHandler(service.NewRecommendationsService(repo))

	rec := recommendationsAuthRequest(
		http.MethodGet,
		"/api/v1/recommendations",
		http.HandlerFunc(handler.List),
	)

	if rec.Code != http.StatusInternalServerError {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusInternalServerError)
	}
}
