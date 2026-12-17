package auth

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestRegisterValidation(t *testing.T) {
	tests := []struct {
		name string
		body string
	}{
		{
			name: "invalid JSON",
			body: `{"email":`,
		},
		{
			name: "invalid email",
			body: `{"email":"invalid","password":"password123","full_name":"Test User"}`,
		},
		{
			name: "short password",
			body: `{"email":"test@example.com","password":"123","full_name":"Test User"}`,
		},
		{
			name: "long password",
			body: `{"email":"test@example.com","password":"` + strings.Repeat("a", 73) + `","full_name":"Test User"}`,
		},
		{
			name: "missing full name",
			body: `{"email":"test@example.com","password":"password123","full_name":" "}`,
		},
		{
			name: "unknown field",
			body: `{"email":"test@example.com","password":"password123","full_name":"Test User","extra":"value"}`,
		},
		{
			name: "phone too long",
			body: `{"email":"test@example.com","password":"password123","full_name":"Test User","phone":"` + strings.Repeat("1", 31) + `"}`,
		},
		{
			name: "multiple JSON objects",
			body: `{"email":"test@example.com","password":"password123","full_name":"Test User"} {}`,
		},
	}

	handler := &Handler{}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodPost, "/api/v1/auth/register", strings.NewReader(tt.body))
			rec := httptest.NewRecorder()

			handler.Register(rec, req)

			if rec.Code != http.StatusBadRequest {
				t.Errorf("status = %d, want %d; body: %s", rec.Code, http.StatusBadRequest, rec.Body.String())
			}
		})
	}
}

func TestLoginValidation(t *testing.T) {
	tests := []struct {
		name string
		body string
	}{
		{name: "invalid JSON", body: `{"email":`},
		{name: "missing email", body: `{"password":"password123"}`},
		{name: "missing password", body: `{"email":"test@example.com"}`},
		{name: "unknown field", body: `{"email":"test@example.com","password":"password123","extra":true}`},
	}

	handler := &Handler{}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodPost, "/api/v1/auth/login", strings.NewReader(tt.body))
			rec := httptest.NewRecorder()

			handler.Login(rec, req)

			if rec.Code != http.StatusBadRequest {
				t.Errorf("status = %d, want %d; body: %s", rec.Code, http.StatusBadRequest, rec.Body.String())
			}
		})
	}
}

func TestCurrentUserWithoutContext(t *testing.T) {
	handler := &Handler{}

	req := httptest.NewRequest(http.MethodGet, "/api/v1/users/me", nil)
	rec := httptest.NewRecorder()

	handler.CurrentUser(rec, req)

	if rec.Code != http.StatusUnauthorized {
		t.Errorf("status = %d, want %d", rec.Code, http.StatusUnauthorized)
	}
}
