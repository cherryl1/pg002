package repository

import (
	"context"
	"errors"
	"pg002/model"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type CategoryRepo struct {
	db *gorm.DB
}

func NewCategoryRepo(db *gorm.DB) *CategoryRepo {
	return &CategoryRepo{db: db}
}

func (r *CategoryRepo) Create(ctx context.Context, category *model.Category) error {
	return gorm.G[model.Category](r.db).Create(ctx, category)
}

// NameExists 同时检查预设分类和当前用户的分类。创建时 excludeID 为 0。
func (r *CategoryRepo) NameExists(ctx context.Context, userID uint, name string, categoryType int, excludeID uint) (bool, error) {
	query := gorm.G[model.Category](r.db).
		Select("id").
		Where("(user_id = ? OR user_id IS NULL) AND name = ? AND type = ?", userID, name, categoryType)
	if excludeID != 0 {
		query = query.Where("id <> ?", excludeID)
	}
	rows, err := query.Limit(1).Find(ctx)
	return len(rows) > 0, err
}

func (r *CategoryRepo) Rename(ctx context.Context, userID, categoryID uint, name string) (int, error) {
	return gorm.G[model.Category](r.db).
		Where("user_id = ? AND id = ?", userID, categoryID).
		Update(ctx, "name", name)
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

var ErrCategoryNotEmpty = errors.New("只能删除空分类")

func (r *CategoryRepo) Delete(
	ctx context.Context,
	userID, categoryID uint,
) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {

		// 校验分类归属并加排他锁
		var category model.Category
		if err := tx.Clauses(clause.Locking{
			Strength: "UPDATE",
		}).Select("id").
			Where("user_id = ? AND id = ?", userID, categoryID).
			First(&category).Error; err != nil {
			return err
		}

		bills, err := gorm.G[model.Bill](tx).
			Select("id").
			Where("category_id = ?", categoryID).
			Limit(1).
			Find(ctx)

		if err != nil {
			return err
		}

		if len(bills) > 0 {
			return ErrCategoryNotEmpty
		}
		rows, err := gorm.G[model.Category](tx).
			Where("user_id = ? AND id = ?", userID, categoryID).Delete(ctx)
		if err != nil {
			return err
		}
		if rows == 0 {
			return gorm.ErrRecordNotFound
		}
		return nil
	})
}
