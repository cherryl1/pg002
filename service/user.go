package service

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"pg002/model"
	"pg002/repository"
	"strings"
	"time"
	"unicode/utf8"

	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

type UserService struct{ users *repository.UserRepo }

func NewUserService(users *repository.UserRepo) *UserService {
	return &UserService{users: users}
}

var (
	ErrEmailExists        = errors.New("邮箱已注册")
	ErrInvalidCredentials = errors.New("邮箱或密码错误")
	ErrInvalidSession     = errors.New("无效的会话")
	ErrInvalidNickname    = errors.New("昵称长度应为 1 到 20 个字符")
)

const SessionLifetime = 24 * time.Hour

func hashToken(token string) string {
	digest := sha256.Sum256([]byte(token))
	return hex.EncodeToString(digest[:])
}

func normalizeNickname(nickname string) (string, error) {
	nickname = strings.TrimSpace(nickname)
	if nickname == "" || utf8.RuneCountInString(nickname) > 20 {
		return "", ErrInvalidNickname
	}
	return nickname, nil
}

func (s *UserService) UpdateNickname(ctx context.Context, userID uint, nickname string) error {
	name, err := normalizeNickname(nickname)
	if err != nil {
		return err
	}
	return s.users.UpdateNickname(ctx, userID, name)
}

func (s *UserService) Register(ctx context.Context, email, password, nickname string) (*model.User, error) {
	nickname, err := normalizeNickname(nickname)
	if err != nil {
		return nil, err
	}
	email = strings.ToLower(email)
	_, err = s.users.FindByEmail(ctx, email)
	if err == nil {
		return nil, ErrEmailExists
	}
	if !errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, err
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return nil, err
	}
	user := &model.User{Email: email, PasswordHash: string(hash), Nickname: nickname}
	// 并发注册时，两次预查可能都没找到，最终由数据库唯一索引保证。
	err = s.users.CreateWithBook(ctx, user, "日常账本")
	if errors.Is(err, gorm.ErrDuplicatedKey) {
		return nil, ErrEmailExists
	}
	if err != nil {
		return nil, err
	}
	return user, nil
}

func (s *UserService) Login(ctx context.Context, email, password string) (*model.User, string, error) {
	user, err := s.users.FindByEmail(ctx, strings.ToLower(email))
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, "", ErrInvalidCredentials
	}
	if err != nil {
		return nil, "", err
	}
	if user.Disabled || len(password) > 72 || bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(password)) != nil {
		return nil, "", ErrInvalidCredentials
	}

	// 原始令牌只发给客户端，数据库只保存摘要。
	token := rand.Text()
	session := &model.Session{TokenHash: hashToken(token), UserID: user.ID, ExpiresAt: time.Now().Add(SessionLifetime)}
	err = s.users.CreateSession(ctx, session, user.PasswordHash)
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, "", ErrInvalidCredentials
	}
	if err != nil {
		return nil, "", err
	}
	return &user, token, nil
}

func (s *UserService) Authenticate(ctx context.Context, token string) (*model.User, error) {
	session, err := s.users.FindSessionByTokenHash(ctx, hashToken(token))
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, ErrInvalidSession
	}
	if err != nil {
		return nil, err
	}
	now := time.Now().UTC()
	if !now.Before(session.ExpiresAt) {
		return nil, ErrInvalidSession
	}
	if session.User.ID == 0 || session.User.Disabled {
		return nil, ErrInvalidSession
	}
	return &session.User, nil
}

func (s *UserService) Logout(ctx context.Context, token string) error {
	return s.users.DeleteSessionByTokenHash(ctx, hashToken(token))
}

func (s *UserService) ChangePassword(ctx context.Context, user *model.User, oldPassword, newPassword string) error {
	if len(oldPassword) > 72 || bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(oldPassword)) != nil {
		return ErrInvalidCredentials
	}
	// 先完成耗时的 bcrypt 计算，再开始数据库事务。
	hash, err := bcrypt.GenerateFromPassword([]byte(newPassword), bcrypt.DefaultCost)
	if err != nil {
		return err
	}
	err = s.users.UpdatePasswordAndRevokeSessions(ctx, user.ID, user.PasswordHash, string(hash))
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return ErrInvalidCredentials
	}
	return err
}
