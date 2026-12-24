package service

import (
	"context"
	"pg002/model"
)

type CategoryRepository interface {
	ListByUserID(ctx context.Context, userID uint) ([]model.Category, error)
}

type CategoryService struct{ categories CategoryRepository }

func NewCategoryService(categories CategoryRepository) *CategoryService {
	return &CategoryService{categories: categories}
}

func (s *CategoryService) List(ctx context.Context, userID uint) ([]model.Category, error) {
	return s.categories.ListByUserID(ctx, userID)
}
