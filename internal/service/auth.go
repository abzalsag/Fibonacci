package service

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/abzalsag/fibonacci/internal/repository/postgres"
	db "github.com/abzalsag/fibonacci/internal/repository/postgres/sqlc"
	"github.com/golang-jwt/jwt/v5"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"golang.org/x/crypto/bcrypt"
)

var (
	ErrEmailExists        = errors.New("email already exists")
	ErrInvalidCredentials = errors.New("invalid email or password")
	ErrUserInactive       = errors.New("user account is not active")
)

type AuthService struct {
	users     *postgres.UserRepository
	jwtSecret []byte
}

type TokenClaims struct {
	jwt.RegisteredClaims
}

func NewAuthService(users *postgres.UserRepository, jwtSecret string) *AuthService {
	return &AuthService{
		users:     users,
		jwtSecret: []byte(jwtSecret),
	}
}

func (s *AuthService) Register(
	ctx context.Context,
	email string,
	password string,
	fullName string,
	phone string,
) (db.User, string, error) {
	email = strings.ToLower(strings.TrimSpace(email))
	fullName = strings.TrimSpace(fullName)
	phone = strings.TrimSpace(phone)

	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return db.User{}, "", fmt.Errorf("hash password: %w", err)
	}

	user, err := s.users.Create(ctx, email, string(hash), fullName, phone)
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			return db.User{}, "", ErrEmailExists
		}
		return db.User{}, "", fmt.Errorf("create user: %w", err)
	}

	token, err := s.generateToken(user)
	if err != nil {
		return db.User{}, "", err
	}

	return user, token, nil
}

func (s *AuthService) Login(
	ctx context.Context,
	email string,
	password string,
) (db.User, string, error) {
	user, err := s.users.GetByEmail(ctx, strings.ToLower(strings.TrimSpace(email)))
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return db.User{}, "", ErrInvalidCredentials
		}
		return db.User{}, "", fmt.Errorf("get user: %w", err)
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(password)); err != nil {
		return db.User{}, "", ErrInvalidCredentials
	}

	if user.Status != "active" {
		return db.User{}, "", ErrUserInactive
	}

	token, err := s.generateToken(user)
	if err != nil {
		return db.User{}, "", err
	}

	return user, token, nil
}

func (s *AuthService) generateToken(user db.User) (string, error) {
	userID := fmt.Sprintf(
		"%08x-%04x-%04x-%04x-%012x",
		user.ID.Bytes[0:4],
		user.ID.Bytes[4:6],
		user.ID.Bytes[6:8],
		user.ID.Bytes[8:10],
		user.ID.Bytes[10:16],
	)

	now := time.Now()

	claims := TokenClaims{
		RegisteredClaims: jwt.RegisteredClaims{
			Subject:   userID,
			Issuer:    "fibonacci",
			IssuedAt:  jwt.NewNumericDate(now),
			ExpiresAt: jwt.NewNumericDate(now.Add(24 * time.Hour)),
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString(s.jwtSecret)
}
