package service

import (
	"context"
	"errors"
	"pg002/model"
	"pg002/repository"
	"strings"
	"unicode/utf8"

	"gorm.io/gorm"
)

var (
	ErrInvalidBookName = errors.New("账本名称应为 1 到 100 个字符")
	ErrBookExists      = errors.New("账本名称已存在")
	ErrBookNotFound    = errors.New("账本不存在")
	ErrLastBook        = repository.ErrLastBook
	ErrBookNotEmpty    = repository.ErrBookNotEmpty
)

type BookRepository interface {
	Create(ctx context.Context, book *model.Book) error
	ListByUserID(ctx context.Context, userID uint) ([]model.Book, error)
	Rename(ctx context.Context, userID, bookID uint, name string) (int, error)
	ExistsForUser(ctx context.Context, userID, bookID uint) (bool, error)
	Delete(ctx context.Context, userID, bookID uint) error
}

type BookService struct{ books BookRepository }

func NewBookService(books BookRepository) *BookService {
	return &BookService{books: books}
}

func normalizeBookName(name string) (string, error) {
	name = strings.TrimSpace(name)
	if name == "" || utf8.RuneCountInString(name) > 100 {
		return "", ErrInvalidBookName
	}
	return name, nil
}

func (s *BookService) Create(ctx context.Context, userID uint, name, remark string) (*model.Book, error) {
	name, err := normalizeBookName(name)
	if err != nil {
		return nil, err
	}
	book := &model.Book{UserID: userID, Name: name, Remark: remark}
	// owner_book 联合唯一索引只限制同一用户下的重名。
	err = s.books.Create(ctx, book)
	if errors.Is(err, gorm.ErrDuplicatedKey) {
		return nil, ErrBookExists
	}
	if err != nil {
		return nil, err
	}
	return book, nil
}

func (s *BookService) List(ctx context.Context, userID uint) ([]model.Book, error) {
	return s.books.ListByUserID(ctx, userID)
}

func (s *BookService) Delete(ctx context.Context, userID, bookID uint) error {
	err := s.books.Delete(ctx, userID, bookID)
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return ErrBookNotFound
	}
	return err
}

func (s *BookService) Rename(ctx context.Context, userID, bookID uint, name string) error {
	name, err := normalizeBookName(name)
	if err != nil {
		return err
	}
	rows, err := s.books.Rename(ctx, userID, bookID, name)
	if errors.Is(err, gorm.ErrDuplicatedKey) {
		return ErrBookExists
	}
	if err != nil {
		return err
	}
	if rows > 0 {
		return nil
	}
	// MySQL 默认只统计实际修改的行。重复提交原名也可能返回 0。
	exists, err := s.books.ExistsForUser(ctx, userID, bookID)
	if err != nil {
		return err
	}
	if !exists {
		return ErrBookNotFound
	}
	return nil
}
