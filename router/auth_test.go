package router_test

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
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

func authRequest(t *testing.T, r http.Handler, method, path string, cookie *http.Cookie, want int) *httptest.ResponseRecorder {
	t.Helper()
	return requestJSON(t, r, method, path, cookie, "", want)
}

func requestJSON(t *testing.T, r http.Handler, method, path string, cookie *http.Cookie, body string, want int) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequest(method, "/api/v1/"+path, strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	if cookie != nil {
		req.AddCookie(cookie)
	}
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	if w.Code != want {
		t.Fatalf("%s %s: got %d, want %d", method, path, w.Code, want)
	}
	return w
}

func registerAndLogin(t *testing.T, r http.Handler) (uint, *http.Cookie) {
	t.Helper()
	email := strings.ToLower(rand.Text()) + "@example.com"
	body := fmt.Sprintf(`{"email":%q,"password":"test-password","nickname":"小明"}`, email)
	w := requestJSON(t, r, "POST", "register", nil, body, 201)
	var user handler.UserResponse
	if err := json.Unmarshal(w.Body.Bytes(), &user); err != nil || user.ID == 0 {
		t.Fatalf("注册响应异常: %s", w.Body.String())
	}
	cookies := requestJSON(t, r, "POST", "login", nil, body, 200).Result().Cookies()
	if len(cookies) != 1 {
		t.Fatal("缺少登录 Cookie")
	}
	return user.ID, cookies[0]
}

func TestUnauthenticated(t *testing.T) {
	// 没有令牌的请求应在中间件返回，不需要连接数据库。
	users := service.NewUserService(nil)
	r := router.New(
		handler.NewUserHandler(users), users,
		handler.NewBookHandler(nil), handler.NewCategoryHandler(nil), handler.NewBillHandler(nil),
	)
	for _, cookie := range []*http.Cookie{nil, {Name: "session", Value: ""}} {
		authRequest(t, r, "GET", "me", cookie, 401)
		authRequest(t, r, "PATCH", "me", cookie, 401)
		authRequest(t, r, "POST", "logout", cookie, 401)
		authRequest(t, r, "PUT", "password", cookie, 401)
		authRequest(t, r, "POST", "books", cookie, 401)
		authRequest(t, r, "GET", "books", cookie, 401)
		authRequest(t, r, "GET", "books/21/bills", cookie, 401)
		authRequest(t, r, "GET", "books/21/statistics/monthly?month=2026-12", cookie, 401)
		authRequest(t, r, "GET", "books/21/statistics/categories?month=2026-12", cookie, 401)
		authRequest(t, r, "GET", "books/21/statistics/trend?month=2026-12&range=6", cookie, 401)
		authRequest(t, r, "PATCH", "books/3", cookie, 401)
		authRequest(t, r, "DELETE", "books/3", cookie, 401)
		authRequest(t, r, "GET", "categories", cookie, 401)
		authRequest(t, r, "POST", "categories", cookie, 401)
		authRequest(t, r, "PATCH", "categories/1", cookie, 401)
		authRequest(t, r, "DELETE", "categories/1", cookie, 401)
		authRequest(t, r, "POST", "bills", cookie, 401)
		authRequest(t, r, "PUT", "bills/42", cookie, 401)
		authRequest(t, r, "DELETE", "bills/42", cookie, 401)
	}
}

// PG002_TEST_DSN 应指向独立的 MySQL 测试库。测试会迁移表并写入随机账号。
func newTestRouter(t *testing.T) (http.Handler, *gorm.DB) {
	t.Helper()
	dsn := os.Getenv("PG002_TEST_DSN")
	if dsn == "" {
		t.Skip("请设置 PG002_TEST_DSN")
	}
	db, err := database.New(config.Config{MySQLDSN: dsn, MaxOpenConns: 2})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { database.Close(db) })
	if err := database.Migrate(db); err != nil {
		t.Fatal(err)
	}
	repo := repository.NewUserRepo(db)
	users := service.NewUserService(repo)
	bookRepo := repository.NewBookRepo(db)
	categoryRepo := repository.NewCategoryRepo(db)
	bookService := service.NewBookService(bookRepo)
	categoryService := service.NewCategoryService(categoryRepo)
	billService := service.NewBillService(repository.NewBillRepo(db), bookRepo, categoryRepo)
	r := router.New(
		handler.NewUserHandler(users), users,
		handler.NewBookHandler(bookService),
		handler.NewCategoryHandler(categoryService),
		handler.NewBillHandler(billService),
	)
	return r, db
}

func TestUpdateNicknameIsolation(t *testing.T) {
	r, _ := newTestRouter(t)
	id, a := registerAndLogin(t, r)
	otherID, b := registerAndLogin(t, r)
	body := fmt.Sprintf(`{"nickname":"  小樱  ","user_id":%d,"email":"other@example.com","disabled":true}`, otherID)
	for range 2 {
		requestJSON(t, r, "PATCH", "me", a, body, 204)
	}
	for _, invalid := range []string{`{}`, `{"nickname":"   "}`, fmt.Sprintf(`{"nickname":%q}`, strings.Repeat("字", 21))} {
		requestJSON(t, r, "PATCH", "me", a, invalid, 400)
	}
	check := func(cookie *http.Cookie, wantID uint, wantName string) {
		t.Helper()
		w := authRequest(t, r, "GET", "me", cookie, 200)
		var got handler.UserResponse
		if err := json.Unmarshal(w.Body.Bytes(), &got); err != nil || got.ID != wantID || got.Nickname != wantName || got.Email == "other@example.com" {
			t.Fatalf("修改昵称后用户信息异常: %s", w.Body.String())
		}
	}
	check(a, id, "小樱")
	check(b, otherID, "小明")
}

func TestAuth(t *testing.T) {
	r, db := newTestRouter(t)
	repo := repository.NewUserRepo(db)
	email := strings.ToLower(rand.Text()) + "@example.com"
	post := func(path, password string, want int) *httptest.ResponseRecorder {
		t.Helper()
		body := fmt.Sprintf(`{"email":%q,"password":%q,"nickname":"小明"}`, email, password)
		w := requestJSON(t, r, "POST", path, nil, body, want)
		if strings.Contains(w.Body.String(), password) || strings.Contains(w.Body.String(), "$2a$") {
			t.Fatalf("%s: unexpected credential leak", path)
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
	login := func() *http.Cookie {
		t.Helper()
		cookies := post("login", password, 200).Result().Cookies()
		if len(cookies) != 1 || !cookies[0].HttpOnly || cookies[0].Name != "session" || cookies[0].Value == "" || cookies[0].Path != "/api/v1" {
			t.Fatal("会话 Cookie 异常")
		}
		return cookies[0]
	}
	pc := login()
	digest := fmt.Sprintf("%x", sha256.Sum256([]byte(pc.Value)))
	var session model.Session
	if err := db.Where("token_hash = ? AND user_id = ?", digest, user.ID).First(&session).Error; err != nil || !session.ExpiresAt.After(time.Now()) {
		t.Fatal("会话异常", err)
	}

	authRequest(t, r, "GET", "me", &http.Cookie{Name: "session", Value: rand.Text()}, 401)
	me := authRequest(t, r, "GET", "me", pc, 200)
	var current handler.UserResponse
	if err := json.Unmarshal(me.Body.Bytes(), &current); err != nil || current.ID != user.ID || current.Email != email || current.Nickname != user.Nickname {
		t.Fatal("当前用户信息异常", err)
	}

	// 保留原 Cookie，单独验证服务器已撤销电脑会话，手机会话仍有效。
	phone := login()
	logout := authRequest(t, r, "POST", "logout", pc, 204)
	cleared := logout.Result().Cookies()
	if len(cleared) != 1 || cleared[0].Name != pc.Name || cleared[0].Path != pc.Path || cleared[0].MaxAge >= 0 {
		t.Fatal("未清除登录时设置的 Cookie")
	}
	authRequest(t, r, "GET", "me", pc, 401)
	authRequest(t, r, "GET", "me", phone, 200)

	phoneDigest := fmt.Sprintf("%x", sha256.Sum256([]byte(phone.Value)))
	if err := db.Model(&model.Session{}).Where("token_hash = ?", phoneDigest).Update("expires_at", time.Now().Add(-time.Hour)).Error; err != nil {
		t.Fatal(err)
	}
	authRequest(t, r, "GET", "me", phone, 401)

	pc, phone = login(), login()
	const newPassword = "new-password"
	change := func(old string, want int) {
		t.Helper()
		body := fmt.Sprintf(`{"old_password":%q,"new_password":%q}`, old, newPassword)
		requestJSON(t, r, "PUT", "password", pc, body, want)
	}
	change("wrong-password", 400)
	authRequest(t, r, "GET", "me", pc, 200)

	// 故意让第二条 SQL 失败，验证第一条 UPDATE 也回滚了。
	if err := db.Callback().Delete().Before("gorm:delete").Register("test:fail_revoke", func(tx *gorm.DB) {
		if tx.Statement.Table == "sessions" {
			tx.AddError(errors.New("模拟会话删除失败"))
		}
	}); err != nil {
		t.Fatal(err)
	}
	change(password, 500)
	if err := db.Callback().Delete().Remove("test:fail_revoke"); err != nil {
		t.Fatal(err)
	}
	after, err := repo.FindByEmail(t.Context(), email)
	if err != nil || after.PasswordHash != user.PasswordHash {
		t.Fatal("密码没有回滚", err)
	}
	authRequest(t, r, "GET", "me", phone, 200)
	change(password, 204)
	authRequest(t, r, "GET", "me", pc, 401)
	authRequest(t, r, "GET", "me", phone, 401)
	post("login", password, 401)
	post("login", newPassword, 200)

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
