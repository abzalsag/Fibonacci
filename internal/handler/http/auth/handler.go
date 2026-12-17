package auth

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/mail"
	"strings"

	"github.com/abzalsag/fibonacci/internal/handler/http/middleware"
	"github.com/abzalsag/fibonacci/internal/repository/postgres"
	db "github.com/abzalsag/fibonacci/internal/repository/postgres/sqlc"
	"github.com/abzalsag/fibonacci/internal/service"
	"github.com/jackc/pgx/v5/pgtype"
)

type Handler struct {
	auth  *service.AuthService
	users *postgres.UserRepository
}

type registerRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
	FullName string `json:"full_name"`
	Phone    string `json:"phone"`
}

type loginRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

type userResponse struct {
	ID        string `json:"id"`
	Email     string `json:"email"`
	FullName  string `json:"full_name"`
	Phone     string `json:"phone,omitempty"`
	Status    string `json:"status"`
	CreatedAt string `json:"created_at"`
}

type authResponse struct {
	User  userResponse `json:"user"`
	Token string       `json:"token"`
}

func NewHandler(authService *service.AuthService, users *postgres.UserRepository) *Handler {
	return &Handler{
		auth:  authService,
		users: users,
	}
}

func (h *Handler) Register(w http.ResponseWriter, r *http.Request) {
	var req registerRequest
	if err := decodeJSON(w, r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	req.Email = strings.TrimSpace(req.Email)
	req.FullName = strings.TrimSpace(req.FullName)

	if _, err := mail.ParseAddress(req.Email); err != nil {
		writeError(w, http.StatusBadRequest, "valid email is required")
		return
	}

	if len(req.Password) < 8 || len(req.Password) > 72 {
		writeError(w, http.StatusBadRequest, "password must be between 8 and 72 bytes")
		return
	}

	if req.FullName == "" || len(req.FullName) > 150 {
		writeError(w, http.StatusBadRequest, "full_name is required and must be at most 150 characters")
		return
	}

	if len(req.Phone) > 30 {
		writeError(w, http.StatusBadRequest, "phone must be at most 30 characters")
		return
	}

	user, token, err := h.auth.Register(
		r.Context(),
		req.Email,
		req.Password,
		req.FullName,
		req.Phone,
	)
	if err != nil {
		if errors.Is(err, service.ErrEmailExists) {
			writeError(w, http.StatusConflict, "email already registered")
			return
		}
		writeError(w, http.StatusInternalServerError, "could not register user")
		return
	}

	writeJSON(w, http.StatusCreated, authResponse{
		User:  toUserResponse(user),
		Token: token,
	})
}

func (h *Handler) Login(w http.ResponseWriter, r *http.Request) {
	var req loginRequest
	if err := decodeJSON(w, r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	if strings.TrimSpace(req.Email) == "" || req.Password == "" {
		writeError(w, http.StatusBadRequest, "email and password are required")
		return
	}

	user, token, err := h.auth.Login(r.Context(), req.Email, req.Password)
	if err != nil {
		if errors.Is(err, service.ErrInvalidCredentials) {
			writeError(w, http.StatusUnauthorized, "invalid email or password")
			return
		}
		if errors.Is(err, service.ErrUserInactive) {
			writeError(w, http.StatusForbidden, "user account is not active")
			return
		}
		writeError(w, http.StatusInternalServerError, "could not login")
		return
	}

	writeJSON(w, http.StatusOK, authResponse{
		User:  toUserResponse(user),
		Token: token,
	})
}

func (h *Handler) CurrentUser(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.UserIDFromContext(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "unauthorized")
		return
	}

	var id pgtype.UUID
	if err := id.Scan(userID); err != nil {
		writeError(w, http.StatusUnauthorized, "invalid user id")
		return
	}

	user, err := h.users.GetByID(r.Context(), id)
	if err != nil {
		writeError(w, http.StatusNotFound, "user not found")
		return
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"user": toUserResponse(user),
	})
}

func toUserResponse(user db.User) userResponse {
	result := userResponse{
		ID:       formatUUID(user.ID.Bytes),
		Email:    user.Email,
		FullName: user.FullName,
		Status:   user.Status,
	}

	if user.Phone.Valid {
		result.Phone = user.Phone.String
	}

	if user.CreatedAt.Valid {
		result.CreatedAt = user.CreatedAt.Time.UTC().Format("2006-01-02T15:04:05Z")
	}

	return result
}

func formatUUID(b [16]byte) string {
	return strings.ToLower(
		hexBytes(b[0:4]) + "-" +
			hexBytes(b[4:6]) + "-" +
			hexBytes(b[6:8]) + "-" +
			hexBytes(b[8:10]) + "-" +
			hexBytes(b[10:16]),
	)
}

func hexBytes(b []byte) string {
	const digits = "0123456789abcdef"
	out := make([]byte, len(b)*2)
	for i, v := range b {
		out[i*2] = digits[v>>4]
		out[i*2+1] = digits[v&0x0f]
	}
	return string(out)
}

func decodeJSON(w http.ResponseWriter, r *http.Request, dst any) error {
	r.Body = http.MaxBytesReader(w, r.Body, 1<<20)

	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()

	if err := decoder.Decode(dst); err != nil {
		return err
	}

	var extra any
	if err := decoder.Decode(&extra); !errors.Is(err, io.EOF) {
		return errors.New("request must contain one JSON object")
	}

	return nil
}

func writeJSON(w http.ResponseWriter, status int, data any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(data)
}

func writeError(w http.ResponseWriter, status int, message string) {
	writeJSON(w, status, map[string]string{
		"error": message,
	})
}
