package router_test

import (
	"crypto/rand"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"pg002/model"
	"strings"
	"testing"
)

func TestBookIsolation(t *testing.T) {
	r, db := newTestRouter(t)
	register := func() *http.Cookie {
		t.Helper()
		email := strings.ToLower(rand.Text()) + "@example.com"
		body := fmt.Sprintf(`{"email":%q,"password":"test-password","nickname":"小明"}`, email)
		requestJSON(t, r, "POST", "register", nil, body, 201)
		cookies := requestJSON(t, r, "POST", "login", nil, body, 200).Result().Cookies()
		if len(cookies) != 1 {
			t.Fatal("缺少登录 Cookie")
		}
		return cookies[0]
	}
	list := func(cookie *http.Cookie, count int) []model.Book {
		t.Helper()
		w := authRequest(t, r, "GET", "books", cookie, 200)
		var books []model.Book
		if err := json.Unmarshal(w.Body.Bytes(), &books); err != nil || len(books) != count {
			t.Fatalf("期望 %d 本，实际 %d 本，解析错误 %v", count, len(books), err)
		}
		return books
	}
	a, b := register(), register()
	const trip = `{"name":"旅行"}`
	requestJSON(t, r, "POST", "books", a, `{"name":"  "}`, 400)
	requestJSON(t, r, "POST", "books", a, trip, 201)
	requestJSON(t, r, "POST", "books", a, trip, 409)
	list(b, 1)
	requestJSON(t, r, "POST", "books", b, trip, 201)
	first, second := list(a, 2), list(b, 2)
	if first[1].Name != "旅行" || second[1].Name != "旅行" || first[1].ID == second[1].ID {
		t.Fatal("两个用户应各有一本独立的旅行账本")
	}

	path := fmt.Sprintf("books/%d", first[1].ID)
	const rename = `{"name":"假期"}`
	requestJSON(t, r, "PATCH", path, b, rename, 404)
	if list(a, 2)[1].Name != "旅行" {
		t.Fatal("用户 B 修改了用户 A 的账本")
	}
	requestJSON(t, r, "PATCH", path, a, `{"name":"日常账本"}`, 409)
	requestJSON(t, r, "PATCH", path, a, rename, 204)
	requestJSON(t, r, "PATCH", path, a, rename, 204)
	if list(a, 2)[1].Name != "假期" || list(b, 2)[1].Name != "旅行" {
		t.Fatal("重命名应只修改用户 A 的目标账本")
	}

	authRequest(t, r, "DELETE", path, b, 404)
	var book model.Book
	if err := db.First(&book, first[1].ID).Error; err != nil {
		t.Fatal(err)
	}
	category := model.Category{UserID: &book.UserID, Name: "交通", Type: 2}
	if err := db.Create(&category).Error; err != nil {
		t.Fatal(err)
	}
	bill := model.Bill{BookID: book.ID, CategoryID: category.ID, Type: 2, Amount: 300, Date: "2026-12-21"}
	if err := db.Create(&bill).Error; err != nil {
		t.Fatal(err)
	}
	authRequest(t, r, "DELETE", path, a, 409)
	authRequest(t, r, "DELETE", fmt.Sprintf("books/%d", first[0].ID), a, 204)
	if list(a, 1)[0].ID != book.ID {
		t.Fatal("应保留有账单的账本")
	}

	// B 有两本空账本，同时发起两个删除请求，只有一个能成功。
	start := make(chan struct{})
	codes := make(chan int, 2)
	for _, target := range second {
		go func(id uint) {
			req := httptest.NewRequestWithContext(t.Context(), "DELETE", fmt.Sprintf("/api/v1/books/%d", id), nil)
			req.AddCookie(b)
			w := httptest.NewRecorder()
			<-start
			r.ServeHTTP(w, req)
			codes <- w.Code
		}(target.ID)
	}
	close(start)
	x, y := <-codes, <-codes
	if !((x == 204 && y == 409) || (x == 409 && y == 204)) {
		t.Fatalf("并发删除期望一次成功、一次冲突，得到 %d 和 %d", x, y)
	}
	list(b, 1)
}
