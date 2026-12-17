package qa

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

type qaRepoFake struct {
	err error
}

func (f *qaRepoFake) CreateQuestion(ctx context.Context, userID, productID, question string) (*postgres.Question, error) {
	return nil, f.err
}

func (f *qaRepoFake) CreateAnswer(ctx context.Context, userID, questionID, answer string) (*postgres.Answer, error) {
	return nil, f.err
}

func (f *qaRepoFake) ListByProduct(ctx context.Context, productID string, limit, offset int) ([]postgres.Question, error) {
	return []postgres.Question{}, f.err
}

func (f *qaRepoFake) DeleteQuestion(ctx context.Context, userID, questionID string) error {
	return f.err
}

func newQAHandler(err error) *Handler {
	repo := &qaRepoFake{err: err}
	return NewHandler(service.NewQAService(repo))
}

func withQAAuth(handler http.HandlerFunc) http.HandlerFunc {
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

func TestCreateQuestionUnauthorized(t *testing.T) {
	h := newQAHandler(nil)
	req := httptest.NewRequest(http.MethodPost, "/", strings.NewReader(`{"product_id":"p1","question":"Is it available?"}`))
	rec := httptest.NewRecorder()

	h.CreateQuestion(rec, req)

	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401, got %d", rec.Code)
	}
}

func TestCreateQuestionValidationAndSuccess(t *testing.T) {
	tests := []struct {
		name string
		body string
		want int
	}{
		{"invalid json", `{`, http.StatusBadRequest},
		{"missing product", `{"question":"Is it available?"}`, http.StatusBadRequest},
		{"short question", `{"product_id":"p1","question":"Hi"}`, http.StatusBadRequest},
		{"success", `{"product_id":"p1","question":"Is it available?"}`, http.StatusCreated},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			h := newQAHandler(nil)
			req := httptest.NewRequest(http.MethodPost, "/", strings.NewReader(tt.body))
			rec := httptest.NewRecorder()

			withQAAuth(h.CreateQuestion)(rec, req)

			if rec.Code != tt.want {
				t.Fatalf("expected %d, got %d: %s", tt.want, rec.Code, rec.Body.String())
			}
		})
	}
}

func TestCreateAnswerValidationAndSuccess(t *testing.T) {
	tests := []struct {
		name string
		body string
		want int
	}{
		{"invalid json", `{`, http.StatusBadRequest},
		{"empty answer", `{"answer":""}`, http.StatusBadRequest},
		{"success", `{"answer":"Yes, available."}`, http.StatusCreated},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			h := newQAHandler(nil)
			req := httptest.NewRequest(http.MethodPost, "/questions/q1/answers", strings.NewReader(tt.body))
			req.SetPathValue("id", "q1")
			rec := httptest.NewRecorder()

			withQAAuth(h.CreateAnswer)(rec, req)

			if rec.Code != tt.want {
				t.Fatalf("expected %d, got %d: %s", tt.want, rec.Code, rec.Body.String())
			}
		})
	}
}

func TestListSuccess(t *testing.T) {
	h := newQAHandler(nil)
	req := httptest.NewRequest(http.MethodGet, "/products/p1/questions?limit=10", nil)
	req.SetPathValue("id", "p1")
	rec := httptest.NewRecorder()

	h.List(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", rec.Code, rec.Body.String())
	}
}

func TestListRepositoryError(t *testing.T) {
	h := newQAHandler(errors.New("database error"))
	req := httptest.NewRequest(http.MethodGet, "/products/p1/questions", nil)
	req.SetPathValue("id", "p1")
	rec := httptest.NewRecorder()

	h.List(rec, req)

	if rec.Code != http.StatusInternalServerError {
		t.Fatalf("expected 500, got %d", rec.Code)
	}
}

func TestDeleteQuestionUnauthorized(t *testing.T) {
	h := newQAHandler(nil)
	req := httptest.NewRequest(http.MethodDelete, "/questions/q1", nil)
	req.SetPathValue("id", "q1")
	rec := httptest.NewRecorder()

	h.DeleteQuestion(rec, req)

	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401, got %d", rec.Code)
	}
}

func TestDeleteQuestionSuccess(t *testing.T) {
	h := newQAHandler(nil)
	req := httptest.NewRequest(http.MethodDelete, "/questions/q1", nil)
	req.SetPathValue("id", "q1")
	rec := httptest.NewRecorder()

	withQAAuth(h.DeleteQuestion)(rec, req)

	if rec.Code != http.StatusNoContent {
		t.Fatalf("expected 204, got %d: %s", rec.Code, rec.Body.String())
	}
}
