package repository

import (
	"context"
	"fmt"
	"pg002/model"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type UserRepo struct{ db *gorm.DB }

func NewUserRepo(db *gorm.DB) *UserRepo {
	return &UserRepo{db: db}
}

func (r *UserRepo) FindByEmail(ctx context.Context, email string) (model.User, error) {
	return gorm.G[model.User](r.db).Where("email = ?", email).First(ctx)
}

func (r *UserRepo) UpdateNickname(ctx context.Context, userID uint, nickname string) error {
	return r.db.WithContext(ctx).Model(&model.User{}).
		Where("id = ?", userID).Update("nickname", nickname).Error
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

func (r *UserRepo) CreateSession(ctx context.Context, session *model.Session, verifiedHash string) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		// 登录校验期间可能刚好改密。锁住同一行再确认，防止旧密码在改密后创建新会话。
		var user model.User
		err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).
			Select("password_hash", "disabled").First(&user, session.UserID).Error
		if err != nil {
			return err
		}
		if user.Disabled || user.PasswordHash != verifiedHash {
			return gorm.ErrRecordNotFound
		}
		return tx.Create(session).Error
	})
}

func (r *UserRepo) FindSessionByTokenHash(ctx context.Context, tokenHash string) (model.Session, error) {
	return gorm.G[model.Session](r.db).Preload("User", nil).Where("token_hash=?", tokenHash).First(ctx)
}

func (r *UserRepo) DeleteSessionByTokenHash(ctx context.Context, tokenHash string) error {
	_, err := gorm.G[model.Session](r.db).Where("token_hash = ?", tokenHash).Delete(ctx)
	return err
}

func (r *UserRepo) UpdatePasswordAndRevokeSessions(ctx context.Context, userID uint, oldHash, newHash string) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		// 如果另一条请求已改密，旧的校验结果不能覆盖新密码。
		result := tx.Model(&model.User{}).
			Where("id = ? AND password_hash = ?", userID, oldHash).
			Update("password_hash", newHash)
		if result.Error != nil {
			return result.Error
		}
		if result.RowsAffected == 0 {
			return gorm.ErrRecordNotFound
		}
		return tx.Where("user_id = ?", userID).Delete(&model.Session{}).Error
	})
}
