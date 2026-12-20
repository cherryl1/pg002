package router_test

import (
	"crypto/rand"
	"crypto/sha256"
	"errors"
	"fmt"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"

	"pg002/config"
	"pg002/database"
	"pg002/handler"
	"pg002/model"
	"pg002/repository"
	"pg002/router"
	"pg002/service"

	"gorm.io/gorm"
)

// PG002_TEST_DSN 应指向独立的 MySQL 测试库。测试会迁移表并写入随机账号。
func TestAuth(t *testing.T) {
	dsn := os.Getenv("PG002_TEST_DSN")
	if dsn == "" {
		t.Skip("请设置 PG002_TEST_DSN")
	}
	db, err := database.New(config.Config{MySQLDSN: dsn, MaxOpenConns: 2})
	if err != nil {
		t.Fatal(err)
	}
	defer database.Close(db)
	if err := database.Migrate(db); err != nil {
		t.Fatal(err)
	}
	repo := repository.NewUserRepo(db)
	r := router.New(handler.NewUserHandler(service.NewUserService(repo)), service.NewUserService(repo))

	email := strings.ToLower(rand.Text()) + "@example.com"
	post := func(path, password string, want int) *httptest.ResponseRecorder {
		t.Helper()
		body := fmt.Sprintf(`{"email":%q,"password":%q,"nickname":"小明"}`, email, password)
		w := httptest.NewRecorder()
		r.ServeHTTP(w, httptest.NewRequest("POST", "/api/v1/"+path, strings.NewReader(body)))
		if w.Code != want || strings.Contains(w.Body.String(), password) || strings.Contains(w.Body.String(), "$2a$") {
			t.Fatalf("%s: status %d, expected %d or unexpected credential leak", path, w.Code, want)
		}
		return w
	}
	const password = "test-password"
	post("login", password, 401)
	post("register", "short", 400)
	post("register", password, 201)
	post("register", password, 409)
	user, err := repo.FindByEmail(t.Context(), email)
	if err != nil || user.PasswordHash == password {
		t.Fatal("注册或密码存储异常", err)
	}
	var books []model.Book
	if err := db.Where("user_id = ?", user.ID).Find(&books).Error; err != nil || len(books) != 1 || books[0].Name != "日常账本" {
		t.Fatal("默认账本异常", err)
	}
	post("login", "wrong-password", 401)
	cookies := post("login", password, 200).Result().Cookies()
	if len(cookies) != 1 || !cookies[0].HttpOnly || cookies[0].Name != "session" {
		t.Fatal("缺少会话 Cookie")
	}
	digest := fmt.Sprintf("%x", sha256.Sum256([]byte(cookies[0].Value)))
	var session model.Session
	if err := db.Where("token_hash = ? AND user_id = ?", digest, user.ID).First(&session).Error; err != nil || !session.ExpiresAt.After(time.Now()) {
		t.Fatal("会话异常", err)
	}

	// 仅在当前测试连接上模拟账本写入失败。
	if err := db.Callback().Create().Before("gorm:create").Register("test:fail_book", func(tx *gorm.DB) {
		if tx.Statement.Table == "books" {
			tx.AddError(errors.New("模拟账本写入失败"))
		}
	}); err != nil {
		t.Fatal(err)
	}
	email = "rollback-" + email
	post("register", password, 500)
	if _, err := repo.FindByEmail(t.Context(), email); !errors.Is(err, gorm.ErrRecordNotFound) {
		t.Fatal("用户没有回滚", err)
	}
}
