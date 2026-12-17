package service

import (
	"testing"
	"time"

	db "github.com/abzalsag/fibonacci/internal/repository/postgres/sqlc"
	"github.com/golang-jwt/jwt/v5"
)

func TestGenerateToken(t *testing.T) {
	auth := NewAuthService(nil, "test-secret")
	tokenString, err := auth.generateToken(db.User{})
	if err != nil {
		t.Fatalf("generateToken() error = %v", err)
	}

	claims := &TokenClaims{}
	token, err := jwt.ParseWithClaims(
		tokenString,
		claims,
		func(token *jwt.Token) (any, error) {
			return []byte("test-secret"), nil
		},
		jwt.WithIssuer("fibonacci"),
	)
	if err != nil {
		t.Fatalf("parse token: %v", err)
	}
	if !token.Valid {
		t.Fatal("expected valid token")
	}
	if claims.Issuer != "fibonacci" {
		t.Errorf("issuer = %q, want fibonacci", claims.Issuer)
	}
	if claims.Subject == "" {
		t.Error("expected non-empty subject")
	}
	if claims.ExpiresAt == nil {
		t.Fatal("expected expiration claim")
	}
	if !claims.ExpiresAt.Time.After(time.Now()) {
		t.Error("expected token expiration to be in the future")
	}
}

func TestGenerateTokenWrongSecret(t *testing.T) {
	auth := NewAuthService(nil, "correct-secret")
	tokenString, err := auth.generateToken(db.User{})
	if err != nil {
		t.Fatalf("generateToken() error = %v", err)
	}

	_, err = jwt.Parse(tokenString, func(token *jwt.Token) (any, error) {
		return []byte("wrong-secret"), nil
	})
	if err == nil {
		t.Fatal("expected signature validation error")
	}
}
