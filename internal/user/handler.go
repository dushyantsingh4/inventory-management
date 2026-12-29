package user

import (
	"encoding/json"
	"errors"
	"fmt"
	"inventory-management/internal/middleware"
	"inventory-management/internal/password"
	"inventory-management/internal/token"
	"inventory-management/internal/validator"
	"log"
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

	// TODO: add maxbytes custom validator in package
	if len(registerRequest.Password) > 72 {
		http.Error(w, "Password length is to much", http.StatusUnprocessableEntity)
		return
	}

	exists, err := h.repo.EmailExists(
		r.Context(),
		registerRequest.Email,
	)

	if err != nil {
		http.Error(w, "Internal Server Error while fetching email", http.StatusInternalServerError)
		return
	}

	if exists {
		http.Error(w, "Email already registered", http.StatusUnprocessableEntity)
		return
	}

	// TODO: check invitation code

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
		// TODO: add role after checking from invitation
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

	accessToken, err := h.tokens.GenerateAccessToken(
		fmt.Sprint(newUser.ID),
		newUser.Username,
		newUser.Email,
		string(newUser.Role),
	)

	if err != nil {
		slog.Error("Failed to generate access token:", "error", err)
		http.Error(w, "Account created. Please log in", http.StatusCreated)
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)

	json.NewEncoder(w).Encode(map[string]any{
		"success": true,
		"message": "User registered successfully",
		"data": map[string]any{
			"user": map[string]any{
				"id":       newUser.ID,
				"username": newUser.Username,
				"email":    newUser.Email,
			},
			"accessToken": accessToken,
			"tokenType":   "Bearer",
			"expires_in":  int(token.AccessTokenTTL.Seconds()),
		},
	})
}

func (h *Handler) LoginUser(w http.ResponseWriter, r *http.Request) {
	var loginRequest LoginRequest

	if err := json.NewDecoder(r.Body).Decode(&loginRequest); err != nil {
		slog.Warn("Failed to decode registration request", "error", err, "method", r.Method, "path", r.URL.Path)
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	loginRequest.Email = strings.TrimSpace(loginRequest.Email)

	if err := validator.Validate(loginRequest); err != nil {
		log.Println(err)
		http.Error(w, "validation failed", http.StatusUnprocessableEntity)
		return
	}

	user, err := h.repo.FindUserByEmail(r.Context(), loginRequest.Email)

	if err != nil {
		slog.Error("Error while fetching user:", "error", err, "method", r.Method, "path", r.URL.Path)
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
		return
	}

	if user.PasswordHash == "" {
		http.Error(w, "User not found with this email", http.StatusUnprocessableEntity)
	}

	if err := password.Verify(loginRequest.Password, user.PasswordHash); err != nil {
		http.Error(w, "Invalid Credentials", http.StatusUnauthorized)
		return
	}

	accessToken, err := h.tokens.GenerateAccessToken(
		fmt.Sprint(user.ID),
		user.Username,
		user.Email,
		string(user.Role),
	)

	if err != nil {
		slog.Error("Failed to generate access token:", "error", err)
		http.Error(w, "Unable to log in! Please try again later", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]any{
		"success": true,
		"message": "User registered successfully",
		"data": map[string]any{
			"user": map[string]any{
				"id":       user.ID,
				"username": user.Username,
				"email":    user.Email,
			},
			"accessToken": accessToken,
			"tokenType":   "Bearer",
			"expires_in":  int(token.AccessTokenTTL.Seconds()),
		},
	})
}

func (h *Handler) GetMe(w http.ResponseWriter, r *http.Request) {
	claims, ok := middleware.GetClaims(r.Context())
	if !ok {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	log.Println(claims)
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]any{
		"success": true,
		"message": "Details fetched successfully",
		"data": map[string]any{
			"userID": claims.Subject,
			"name":   claims.Name,
			"email":  claims.Email,
			"role":   claims.Role,
		},
	})
}
