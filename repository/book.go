package repository

import (
	"context"
	"errors"
	"pg002/model"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type BookRepo struct{ db *gorm.DB }

func NewBookRepo(db *gorm.DB) *BookRepo {
	return &BookRepo{db: db}
}

func (r *BookRepo) Create(ctx context.Context, book *model.Book) error {
	return gorm.G[model.Book](r.db).Create(ctx, book)
}

func (r *BookRepo) ListByUserID(ctx context.Context, userID uint) ([]model.Book, error) {
	return gorm.G[model.Book](r.db).
		Where("user_id = ?", userID).
		Order("id ASC").Find(ctx)
}

func (r *BookRepo) Rename(
	ctx context.Context,
	userID, bookID uint,
	name string,
) (int, error) {
	return gorm.G[model.Book](r.db).
		Where("id = ? AND user_id = ?", bookID, userID).
		Update(ctx, "name", name)
}

func (r *BookRepo) ExistsForUser(ctx context.Context, userID, bookID uint) (bool, error) {
	count, err := gorm.G[model.Book](r.db).
		Where("id = ? AND user_id = ?", bookID, userID).
		Count(ctx, "*")
	return count > 0, err
}

var (
	ErrLastBook     = errors.New("至少保留一个账本")
	ErrBookNotEmpty = errors.New("只能删除空账本")
)

func (r *BookRepo) Delete(ctx context.Context, userID, bookID uint) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		// 1. 同一用户的删除请求先锁同一行，再统计剩余账本。
		var user model.User
		err := tx.Clauses(clause.Locking{
			Strength: "UPDATE",
		}).Select("id").First(&user, userID).Error
		if err != nil {
			return err
		}

		// 2. 校验归属并锁住账本，防止检查期间有新账单通过外键关联进来。
		_, err = gorm.G[model.Book](tx, clause.Locking{Strength: "UPDATE"}).
			Select("id").Where("id = ? AND user_id = ?", bookID, userID).First(ctx)
		if err != nil {
			return err
		}

		// 3. 检查账本数量是否大于 1。
		count, err := gorm.G[model.Book](tx).Where("user_id = ?", userID).Count(ctx, "id")
		if err != nil {
			return err
		}
		if count <= 1 {
			return ErrLastBook
		}

		// 4. 只需检查一笔，避免读取整本账。
		bills, err := gorm.G[model.Bill](tx).Select("id").
			Where("book_id = ?", bookID).Limit(1).Find(ctx)
		if err != nil {
			return err
		}
		if len(bills) > 0 {
			return ErrBookNotEmpty
		}

		// 5. 删除时仍然限定当前用户和目标账本。
		rows, err := gorm.G[model.Book](tx).
			Where("user_id = ? AND id = ?", userID, bookID).Delete(ctx)
		if err != nil {
			return err
		}
		if rows == 0 {
			return gorm.ErrRecordNotFound
		}
		return nil
	})
}
