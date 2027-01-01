package category

import (
	"context"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type Repository struct {
	db *gorm.DB
}

func NewRepository(db *gorm.DB) *Repository {
	return &Repository{
		db: db,
	}
}

func (repo *Repository) Insert(ctx context.Context, category *Category) error {
	return gorm.G[Category](repo.db).Create(ctx, category)
}

func (repo *Repository) Update(ctx context.Context, category *Category) error {
	result := repo.db.WithContext(ctx).
		Model(category).
		Where("id = ?", category.ID).
		Clauses(clause.Returning{}).
		Updates(map[string]any{
			"name":        category.Name,
			"description": category.Description,
			"parent_id":   category.ParentID,
		})

	if result.Error != nil {
		return result.Error
	}

	if result.RowsAffected == 0 {
		return gorm.ErrRecordNotFound
	}

	return nil
}

func (repo *Repository) List(ctx context.Context, limit int, page int, args ...map[string]string) ([]Category, error) {
	if page == 0 {
		page = 1
	}

	if limit == 0 {
		limit = 20
	}

	offset := (page - 1) * limit

	categories, err := gorm.G[Category](repo.db).Order("id ASC").Limit(limit).Offset(offset).Find(ctx)

	return categories, err
}

func (repo *Repository) GetByID(ctx context.Context, id int64) (Category, error) {
	category, err := gorm.G[Category](repo.db).Where("id = ?", id).Take(ctx)
	return category, err
}

func (repo *Repository) Delete(ctx context.Context, id int64) error {
	result, err := gorm.G[Category](repo.db).Where("id = ?", id).Delete(ctx)

	if err != nil {
		return err
	}

	if result == 0 {
		return gorm.ErrRecordNotFound
	}

	return nil
}

func (repo *Repository) Count(ctx context.Context) (int64, error) {
	count, err := gorm.G[Category](repo.db).Count(ctx, "*")
	return count, err
}
