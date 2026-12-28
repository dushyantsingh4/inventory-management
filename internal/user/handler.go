package user

import (
	"encoding/json"
	"errors"
	"inventory-management/internal/password"
	"inventory-management/internal/token"
	"inventory-management/internal/validator"
	"log/slog"
	"net/http"
	"strings"
)

type Handler struct {
	repo   *Repository
	tokens *token.Manager
}

func NewHandler(repo *Repository, tokens *token.Manager) *Handler {
	return &Handler{
		repo:   repo,
		tokens: tokens,
	}
}

func (h *Handler) RegisterUser(w http.ResponseWriter, r *http.Request) {
	var registerRequest RegisterRequest

	if err := json.NewDecoder(r.Body).Decode(&registerRequest); err != nil {
		slog.Warn("Failed to decode registration request", "error", err, "method", r.Method, "path", r.URL.Path)
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	registerRequest.Username = strings.TrimSpace(registerRequest.Username)
	registerRequest.Email = strings.TrimSpace(registerRequest.Email)

	if err := validator.Validate(registerRequest); err != nil {
		http.Error(w, "validation failed", http.StatusUnprocessableEntity)
		return
	}

	exists, err := h.repo.EmailExists(
		r.Context(),
		registerRequest.Email,
	)

	if err != nil {
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
		return
	}

	if exists {
		http.Error(w, "Email already registered", http.StatusUnprocessableEntity)
		return
	}

	// TODO: check invitation code

	// TODO: add maxbytes custom validator in package
	if len(registerRequest.Password) > 72 {
		http.Error(w, "Password length is to much", http.StatusUnprocessableEntity)
		return
	}

	passwordHash, err := password.Hash(registerRequest.Password)

	if err != nil {
		slog.Error("Failed to hash password", "error", err)
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
		return
	}

	newUser := User{
		Username:     registerRequest.Username,
		Email:        registerRequest.Email,
		PasswordHash: passwordHash,
	}

	err = h.repo.Register(
		r.Context(),
		&newUser,
		registerRequest.InvitationCode,
	)

	switch {
	case errors.Is(err, ErrInvalidInvitation):
		http.Error(w, "Invalid or expired invitation",
			http.StatusUnprocessableEntity)
		return

	case errors.Is(err, ErrUserExists):
		http.Error(w, "Username or email already exists",
			http.StatusConflict)
		return

	case err != nil:
		slog.Error("Failed to register user", "error", err)
		http.Error(w, "Internal Server Error",
			http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)

	json.NewEncoder(w).Encode(map[string]any{
		"success": true,
		"message": "User registered successfully",
		"data": map[string]any{
			"id":       newUser.ID,
			"username": newUser.Username,
			"email":    newUser.Email,
			"role":     newUser.Role,
		},
	})
}
