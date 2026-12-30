package service

import (
	"context"
	"errors"
	"strings"
	"unicode/utf8"

	"pg002/model"
	"pg002/repository"

	"gorm.io/gorm"
)

var (
	ErrInvalidCategoryName = errors.New("分类名称长度应为 1 到 100 个字符")
	ErrCategoryExists      = errors.New("同一收支类型下已有同名分类")
)

type CategoryRepository interface {
	ListByUserID(ctx context.Context, userID uint) ([]model.Category, error)
	FindForUser(ctx context.Context, userID, categoryID uint) (model.Category, error)
	NameExists(ctx context.Context, userID uint, name string, categoryType int, excludeID uint) (bool, error)
	Create(ctx context.Context, category *model.Category) error
	Rename(ctx context.Context, userID, categoryID uint, name string) (int, error)
	Delete(ctx context.Context, userID, categoryID uint) error
}

type CategoryService struct{ categories CategoryRepository }

func NewCategoryService(categories CategoryRepository) *CategoryService {
	return &CategoryService{categories: categories}
}

func (s *CategoryService) List(ctx context.Context, userID uint) ([]model.Category, error) {
	return s.categories.ListByUserID(ctx, userID)
}

func (s *CategoryService) availableName(ctx context.Context, userID uint, name string, categoryType int, excludeID uint) (string, error) {
	name = strings.TrimSpace(name)
	if name == "" || utf8.RuneCountInString(name) > 100 {
		return "", ErrInvalidCategoryName
	}
	exists, err := s.categories.NameExists(ctx, userID, name, categoryType, excludeID)
	if err != nil {
		return "", err
	}
	if exists {
		return "", ErrCategoryExists
	}
	return name, nil
}

func (s *CategoryService) Create(ctx context.Context, userID uint, name string, categoryType int) (*model.Category, error) {
	if categoryType != 1 && categoryType != 2 {
		return nil, ErrInvalidBillType
	}
	name, err := s.availableName(ctx, userID, name, categoryType, 0)
	if err != nil {
		return nil, err
	}
	category := &model.Category{UserID: &userID, Name: name, Type: categoryType}
	// 并发写入可能同时通过预查，由 owner_category 唯一索引兜底。
	if err := s.categories.Create(ctx, category); err != nil {
		if errors.Is(err, gorm.ErrDuplicatedKey) {
			return nil, ErrCategoryExists
		}
		return nil, err
	}
	return category, nil
}

func (s *CategoryService) ownedCategory(ctx context.Context, userID, categoryID uint) (model.Category, error) {
	category, err := s.categories.FindForUser(ctx, userID, categoryID)
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return model.Category{}, ErrCategoryNotFound
	}
	if err != nil {
		return model.Category{}, err
	}
	if category.UserID == nil || *category.UserID != userID {
		return model.Category{}, ErrCategoryNotFound
	}
	return category, nil
}

func (s *CategoryService) Rename(ctx context.Context, userID, categoryID uint, name string) error {
	category, err := s.ownedCategory(ctx, userID, categoryID)
	if err != nil {
		return err
	}
	name, err = s.availableName(ctx, userID, name, category.Type, categoryID)
	if err != nil {
		return err
	}
	rows, err := s.categories.Rename(ctx, userID, categoryID, name)
	if errors.Is(err, gorm.ErrDuplicatedKey) {
		return ErrCategoryExists
	}
	if err != nil {
		return err
	}
	if rows == 0 {
		// MySQL 重复提交原名也可能返回 0，复查以区分并发删除。
		_, err = s.ownedCategory(ctx, userID, categoryID)
	}
	return err
}

func (s *CategoryService) Delete(ctx context.Context, userID, categoryID uint) error {
	err := s.categories.Delete(ctx, userID, categoryID)
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return ErrCategoryNotFound
	}
	if errors.Is(err, gorm.ErrForeignKeyViolated) {
		return repository.ErrCategoryNotEmpty
	}
	return err
}
