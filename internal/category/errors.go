package category

import (
	"errors"
	"net/http"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

func getErrorResponse(err error) (string, int) {

	if errors.Is(err, pgx.ErrNoRows) {
		return "Category not found", http.StatusNotFound
	}

	var pgErr *pgconn.PgError

	if errors.As(err, &pgErr) {
		switch pgErr.ConstraintName {

		case "fk_category_parent":
			return "Parent category does not exist",
				http.StatusUnprocessableEntity

		case "categories_name_key":
			return "Category name already exists",
				http.StatusConflict

		case "chk_category_parent":
			return "Category cannot be its own parent",
				http.StatusUnprocessableEntity
		}
	}

	return "Internal Server Error",
		http.StatusInternalServerError
}
