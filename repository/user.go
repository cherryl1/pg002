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

// TODO: 实现按邮箱查询和创建用户的方法。用 context.Context 传递请求上下文。

func (r *UserRepo) Create(ctx context.Context, user *model.User) error {
	err := gorm.G[model.User](r.db).Create(ctx, user)
	if err != nil {
		return fmt.Errorf("failed to create user:%w", err)
	}
	return nil
}
