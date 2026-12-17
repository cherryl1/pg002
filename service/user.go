package service

import (
	"context"
	"pg002/model"
	"pg002/repository"

	"golang.org/x/crypto/bcrypt"
)

type UserService struct{ users *repository.UserRepo }

func NewUserService(users *repository.UserRepo) *UserService {
	return &UserService{users: users}
}

// TODO: 实现注册逻辑。先考虑重复邮箱、密码保存和默认账本的事务边界。
func (s *UserService) Register(ctx context.Context, email, password, nickname string) (*model.User, error) {
	//检查邮箱是否注册
	//...
	/*
			 _, err := s.users.FindByEmail(ctx, email)

		    if err == nil {
		        return nil, ErrEmailExists
		    }

		    if !errors.Is(err, gorm.ErrRecordNotFound) {
		        return nil, err
		    }
	*/
	//错误处理
	//...
	//...
	//密码的哈希
	hash, err := bcrypt.GenerateFromPassword(
		[]byte(password),
		bcrypt.DefaultCost,
	)
	if err != nil {
		return nil, err
	}
	//构造用户
	user := &model.User{
		Email:        email,
		PasswordHash: string(hash),
		Nickname:     nickname,
	}
	if err := s.users.Create(ctx, user); err != nil {
		return nil, err
	}
	return user, nil
}
