package repository

import (
	"context"
	"fmt"
	"pg002/model"

	"gorm.io/gorm"
)

type UserRepo struct{ db *gorm.DB }

func NewUserRepo(db *gorm.DB) *UserRepo {
	return &UserRepo{db: db}
}

func (r *UserRepo) FindByEmail(ctx context.Context, email string) (model.User, error) {
	return gorm.G[model.User](r.db).Where("email = ?", email).First(ctx)
}

func (r *UserRepo) CreateWithBook(ctx context.Context, user *model.User, name string) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Create(user).Error; err != nil {
			return fmt.Errorf("create user: %w", err)
		}
		// 第一次插入后 GORM 会回填 user.ID。两次写入必须共用 tx。
		book := model.Book{UserID: user.ID, Name: name}
		if err := tx.Create(&book).Error; err != nil {
			return fmt.Errorf("create book: %w", err)
		}
		return nil
	})
}

func (r *UserRepo) CreateSession(ctx context.Context, session *model.Session) error {
	return gorm.G[model.Session](r.db).Create(ctx, session)
}
func (r *UserRepo) FindSessionByTokenHash(ctx context.Context, tokenHash string) (model.Session, error) {
	return gorm.G[model.Session](r.db).Preload("User", nil).Where("token_hash=?", tokenHash).First(ctx)
}
