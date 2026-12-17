package notifications

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/abzalsag/fibonacci/internal/handler/http/middleware"
	"github.com/abzalsag/fibonacci/internal/repository/postgres"
	"github.com/abzalsag/fibonacci/internal/service"
	"github.com/golang-jwt/jwt/v5"
	"time"
)

type notificationsHandlerRepo struct {
	items  []postgres.Notification
	userID string
	limit  int
	err    error
}

func (f *notificationsHandlerRepo) List(_ context.Context, userID string, limit int) ([]postgres.Notification, error) {
	f.userID, f.limit = userID, limit
	return f.items, f.err
}

func notificationsTestToken(t *testing.T) string {
	t.Helper()
	claims := jwt.RegisteredClaims{
		Subject:   "test-user",
		Issuer:    "fibonacci",
		ExpiresAt: jwt.NewNumericDate(time.Now().Add(time.Hour)),
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	value, err := token.SignedString([]byte("test-secret"))
	if err != nil {
		t.Fatal(err)
	}
	return value
}

func notificationsRequest(t *testing.T, handler http.Handler, target string, authenticated bool) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequest(http.MethodGet, target, nil)
	if authenticated {
		req.Header.Set("Authorization", "Bearer "+notificationsTestToken(t))
	}
	rec := httptest.NewRecorder()
	if authenticated {
		middleware.Authenticate("test-secret")(handler).ServeHTTP(rec, req)
	} else {
		handler.ServeHTTP(rec, req)
	}
	return rec
}

func TestNotificationsHandlerList(t *testing.T) {
	repo := &notificationsHandlerRepo{
		items: []postgres.Notification{{ID: "n1", ProductID: "p1", ProductTitle: "Phone", CurrentPrice: 90000, TargetPrice: 85000}},
	}
	handler := NewHandler(service.NewNotificationsService(repo))

	rec := notificationsRequest(t, http.HandlerFunc(handler.List), "/notifications", true)
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, body=%s", rec.Code, rec.Body.String())
	}
	if rec.Header().Get("Content-Type") != "application/json" {
		t.Fatalf("unexpected content type: %s", rec.Header().Get("Content-Type"))
	}

	var body struct {
		Items []postgres.Notification `json:"items"`
		Total int                     `json:"total"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatal(err)
	}
	if body.Total != 1 || len(body.Items) != 1 || body.Items[0].ID != "n1" {
		t.Fatalf("unexpected response: %#v", body)
	}
	if repo.userID != "test-user" || repo.limit != 20 {
		t.Fatalf("unexpected repo args: user=%s limit=%d", repo.userID, repo.limit)
	}
}

func TestNotificationsHandlerLimit(t *testing.T) {
	tests := []struct {
		name       string
		query      string
		wantStatus int
		wantLimit  int
	}{
		{name: "custom", query: "?limit=50", wantStatus: http.StatusOK, wantLimit: 50},
		{name: "minimum", query: "?limit=1", wantStatus: http.StatusOK, wantLimit: 1},
		{name: "maximum", query: "?limit=100", wantStatus: http.StatusOK, wantLimit: 100},
		{name: "zero", query: "?limit=0", wantStatus: http.StatusBadRequest},
		{name: "too large", query: "?limit=101", wantStatus: http.StatusBadRequest},
		{name: "invalid", query: "?limit=abc", wantStatus: http.StatusBadRequest},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := &notificationsHandlerRepo{}
			handler := NewHandler(service.NewNotificationsService(repo))
			rec := notificationsRequest(t, http.HandlerFunc(handler.List), "/notifications"+tt.query, true)

			if rec.Code != tt.wantStatus {
				t.Fatalf("status = %d, want %d; body=%s", rec.Code, tt.wantStatus, rec.Body.String())
			}
			if tt.wantStatus == http.StatusOK && repo.limit != tt.wantLimit {
				t.Fatalf("limit = %d, want %d", repo.limit, tt.wantLimit)
			}
		})
	}
}

func TestNotificationsHandlerUnauthorized(t *testing.T) {
	handler := NewHandler(service.NewNotificationsService(&notificationsHandlerRepo{}))
	rec := notificationsRequest(t, http.HandlerFunc(handler.List), "/notifications", false)

	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("status = %d, want 401", rec.Code)
	}
}

func TestNotificationsHandlerRepositoryError(t *testing.T) {
	repo := &notificationsHandlerRepo{err: errors.New("database unavailable")}
	handler := NewHandler(service.NewNotificationsService(repo))
	rec := notificationsRequest(t, http.HandlerFunc(handler.List), "/notifications", true)

	if rec.Code != http.StatusInternalServerError {
		t.Fatalf("status = %d, want 500", rec.Code)
	}
}
