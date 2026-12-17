package postgres

import (
	"context"
	"fmt"
	"net/url"
	"os"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

func newUsersIntegrationPool(t *testing.T) *pgxpool.Pool {
	t.Helper()

	databaseURL := os.Getenv("FIBONACCI_TEST_DATABASE_URL")
	if databaseURL == "" {
		t.Fatal("FIBONACCI_TEST_DATABASE_URL is required")
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	pool, err := pgxpool.New(ctx, databaseURL)
	if err != nil {
		t.Fatalf("create test database pool: %v", err)
	}

	if err := pool.Ping(ctx); err != nil {
		pool.Close()
		t.Fatalf("ping test database: %v", err)
	}

	t.Cleanup(pool.Close)

	return pool
}

func TestUserRepositoryIntegration_CreateAndGet(t *testing.T) {
	pool := newUsersIntegrationPool(t)
	repo := NewUserRepository(pool)

	ctx := context.Background()
	email := fmt.Sprintf("integration-%d@example.test", time.Now().UnixNano())

	user, err := repo.Create(
		ctx,
		email,
		"hashed-password",
		"Integration Test User",
		"+77000000000",
	)
	if err != nil {
		t.Fatalf("create user: %v", err)
	}

	t.Cleanup(func() {
		_, _ = pool.Exec(context.Background(), "DELETE FROM users WHERE email = $1", email)
	})

	if !user.ID.Valid {
		t.Fatal("created user has invalid UUID")
	}

	if user.Email != email {
		t.Errorf("email = %q, want %q", user.Email, email)
	}

	if user.FullName != "Integration Test User" {
		t.Errorf("full name = %q, want %q", user.FullName, "Integration Test User")
	}

	foundByEmail, err := repo.GetByEmail(ctx, email)
	if err != nil {
		t.Fatalf("get user by email: %v", err)
	}

	if foundByEmail.ID != user.ID {
		t.Errorf("email lookup returned a different user ID")
	}

	foundByID, err := repo.GetByID(ctx, user.ID)
	if err != nil {
		t.Fatalf("get user by ID: %v", err)
	}

	if foundByID.Email != email {
		t.Errorf("ID lookup email = %q, want %q", foundByID.Email, email)
	}
}

func TestUserRepositoryIntegration_DuplicateEmail(t *testing.T) {
	pool := newUsersIntegrationPool(t)
	repo := NewUserRepository(pool)

	ctx := context.Background()
	email := fmt.Sprintf("duplicate-%d@example.test", time.Now().UnixNano())

	_, err := repo.Create(ctx, email, "hash-1", "First User", "")
	if err != nil {
		t.Fatalf("create first user: %v", err)
	}

	t.Cleanup(func() {
		_, _ = pool.Exec(context.Background(), "DELETE FROM users WHERE lower(email) = lower($1)", email)
	})

	_, err = repo.Create(ctx, email, "hash-2", "Second User", "")
	if err == nil {
		t.Fatal("expected duplicate email error, got nil")
	}

	_ = url.URL{}
}
