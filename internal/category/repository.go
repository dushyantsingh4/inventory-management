package category

import (
	"context"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Repository struct {
	db *pgxpool.Pool
}

func NewRepository(db *pgxpool.Pool) *Repository {
	return &Repository{
		db: db,
	}
}

func (repo *Repository) Insert(ctx context.Context, category *Category) error {
	query := `INSERT INTO categories (
		name,
		description,
		parent_id
	) VALUES ($1, $2, $3) RETURNING updated_at`

	err := repo.db.QueryRow(ctx, query, category.Name, category.Description, category.ParentID).Scan(&category.UpdatedAt)

	return err
}

func (repo *Repository) Update(ctx context.Context, category *Category) error {
	query := `UPDATE categories SET name = $1, description = $2, parent_id = $3 WHERE id = $4 RETURNING created_at, updated_at`

	err := repo.db.QueryRow(ctx, query, category.Name, category.Description, category.ParentID, category.ID).Scan(&category.CreatedAt, &category.UpdatedAt)

	return err
}

func (repo *Repository) List(ctx context.Context, limit int, page int, args ...map[string]string) ([]Category, error) {
	if page == 0 {
		page = 1
	}

	if limit == 0 {
		limit = 20
	}

	offset := (page - 1) * limit

	query := `SELECT id, name, description, parent_id, created_at, updated_at FROM categories ORDER BY id ASC LIMIT $1 OFFSET $2`

	rows, err := repo.db.Query(ctx, query, limit, offset)

	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, pgx.RowToStructByName[Category])
}

func (repo *Repository) GetByID(ctx context.Context, id int64) (Category, error) {
	var category Category

	query := `SELECT id, name, description, parent_id, created_at, updated_at FROM categories WHERE id = $1`

	err := repo.db.QueryRow(ctx, query, id).Scan(&category.ID, &category.Name, &category.Description, &category.ParentID, &category.CreatedAt, &category.UpdatedAt)

	return category, err
}

func (repo *Repository) Delete(ctx context.Context, id int64) error {
	query := `DELETE FROM categories WHERE id = $1`

	result, err := repo.db.Exec(ctx, query, id)

	if err != nil {
		return err
	}

	if result.RowsAffected() == 0 {
		return pgx.ErrNoRows
	}

	return nil
}

func (repo *Repository) Count(ctx context.Context) (int64, error) {
	var total int64

	query := `SELECT COUNT(*) FROM categories`

	err := repo.db.QueryRow(ctx, query).Scan(&total)

	return total, err
}
