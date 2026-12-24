package repository

import (
	"context"
	"pg002/model"

	"gorm.io/gorm"
)

type CategoryRepo struct {
	db *gorm.DB
}

func NewCategoryRepo(db *gorm.DB) *CategoryRepo {
	return &CategoryRepo{db: db}
}

func (r *CategoryRepo) ListByUserID(
	ctx context.Context,
	userID uint,
) ([]model.Category, error) {
	return gorm.G[model.Category](r.db).
		Where("user_id = ? OR user_id IS NULL", userID).
		Order("id ASC").
		Find(ctx)
}

func (r *CategoryRepo) FindForUser(
	ctx context.Context,
	userID, categoryID uint,
) (model.Category, error) {
	return gorm.G[model.Category](r.db).
		Where("(user_id = ? OR user_id IS NULL) AND id = ?", userID, categoryID).
		First(ctx)
}
