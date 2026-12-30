package category

import (
	"encoding/json"
	"errors"
	"inventory-management/internal/pagination"
	"inventory-management/internal/response"
	"inventory-management/internal/validator"
	"log/slog"
	"net/http"
	"strconv"
	"strings"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

type Handler struct {
	repo *Repository
}

func NewHandler(repo *Repository) *Handler {
	return &Handler{
		repo: repo,
	}
}

func (h *Handler) Create(w http.ResponseWriter, r *http.Request) {
	var createRequest CreateRequest
	if err := json.NewDecoder(r.Body).Decode(&createRequest); err != nil {
		slog.Warn("Failed to decode category request", "method", r.Method, "path", r.URL.Path, "error", err)
		response.JSON(w, "Invalid request body", http.StatusBadRequest, nil)
		return
	}

	createRequest.Name = strings.TrimSpace(createRequest.Name)
	createRequest.Description = strings.TrimSpace(createRequest.Description)

	if err := validator.Validate(createRequest); err != nil {
		response.JSON(w, "Validation failed", http.StatusUnprocessableEntity, nil)
		return
	}

	newCategory := Category{
		Name:        createRequest.Name,
		Description: createRequest.Description,
		ParentID:    createRequest.ParentID,
	}

	err := h.repo.Insert(r.Context(), &newCategory)

	if err != nil {
		var pgErr *pgconn.PgError

		if errors.As(err, &pgErr) {
			switch pgErr.Code {

			case "23503":
				if pgErr.ConstraintName == "fk_category_parent" {
					response.JSON(
						w,
						"Parent category does not exist",
						http.StatusUnprocessableEntity,
						nil,
					)
					return
				}

			case "23505":
				if pgErr.ConstraintName == "categories_name_key" {
					response.JSON(
						w,
						"Category name already exists",
						http.StatusConflict,
						nil,
					)
					return
				}

			case "23514":
				if pgErr.ConstraintName == "chk_category_parent" {
					response.JSON(
						w,
						"Category cannot be its own parent",
						http.StatusUnprocessableEntity,
						nil,
					)
					return
				}
			}
		}

		slog.Error(
			"Failed to insert category",
			"error", err,
			"method", r.Method,
			"path", r.URL.Path,
		)

		response.JSON(
			w,
			"Internal Server Error",
			http.StatusInternalServerError,
			nil,
		)
		return
	}
	response.JSON(w, "Category created successfully", http.StatusCreated, newCategory)
}

func (h *Handler) List(w http.ResponseWriter, r *http.Request) {
	// var listRequest ListRequset
	query := r.URL.Query()

	page, err := strconv.Atoi(query.Get("page"))

	if err != nil || page < 1 {
		page = 1
	}

	limit, err := strconv.Atoi(query.Get("limit"))

	if err != nil || limit < 1 {
		limit = 20
	}

	if limit > 100 {
		limit = 100
	}

	categories, err := h.repo.List(r.Context(), limit, page)

	if err != nil {
		response.JSON(w, "Internal server error", http.StatusInternalServerError, nil)
		return
	}

	count, err := h.repo.Count(r.Context())

	if err != nil {
		response.JSON(w, "Internal server error", http.StatusInternalServerError, nil)
		return
	}

	meta := pagination.NewMeta(page, limit, count)

	response.JSON(w, "Categories fetched successfully", http.StatusOK, map[string]any{
		"items":      categories,
		"pagination": meta,
	})
}

func (h *Handler) GetByID(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)

	if err != nil || id < 1 {
		response.JSON(w, "Invalid category ID", http.StatusBadRequest, nil)
		return
	}

	category, err := h.repo.GetByID(r.Context(), id)

	if err != nil {
		response.JSON(w, "Invalid Request", http.StatusBadRequest, nil)
		return
	}
	response.JSON(w, "Category fetched successfully", http.StatusOK, category)
}

func (h *Handler) Update(w http.ResponseWriter, r *http.Request) {
	var updateRequest UpdateRequest

	if err := json.NewDecoder(r.Body).Decode(&updateRequest); err != nil {
		response.JSON(w, "invalid request body", http.StatusBadRequest, nil)
		return
	}

	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)

	if err != nil || id < 1 {
		response.JSON(w, "Invalid category id", http.StatusBadRequest, nil)
		return
	}

	updateRequest.Name = strings.TrimSpace(updateRequest.Name)
	updateRequest.Description = strings.TrimSpace(updateRequest.Description)

	if err := validator.Validate(updateRequest); err != nil {
		response.JSON(w, "validation failed", http.StatusUnprocessableEntity, nil)
		return
	}

	updatedCategory := Category{
		ID:          id,
		Name:        updateRequest.Name,
		Description: updateRequest.Description,
		ParentID:    updateRequest.ParentID,
	}

	if err := h.repo.Update(r.Context(), &updatedCategory); err != nil {
		message, status := getErrorResponse(err)

		if status == http.StatusInternalServerError {
			slog.Error(
				"Failed to insert category",
				"error", err,
				"method", r.Method,
				"path", r.URL.Path,
			)
		}
		response.JSON(w, message, status, nil)
		return
	}

	response.JSON(w, "Category updated successfully", http.StatusOK, updatedCategory)
}

func (h *Handler) Delete(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)

	if err != nil || id < 1 {
		response.JSON(w, "Invalid request", http.StatusBadRequest, nil)
		return
	}

	if err := h.repo.Delete(r.Context(), id); err != nil {
		var pgErr *pgconn.PgError
		if errors.Is(err, pgx.ErrNoRows) {
			response.JSON(w, "Category not found", http.StatusNotFound, nil)
			return
		}

		if errors.As(err, &pgErr) && pgErr.Code == "23503" {
			response.JSON(w, "Category has dependent records", http.StatusConflict, nil)
			return
		}

		slog.Error("Failed to delete category", "error", err)
		response.JSON(w, "Internal Server Error", http.StatusInternalServerError, nil)
		return
	}

	response.JSON(w, "Category deleted successfully", http.StatusOK, nil)
}
