package router_test

import (
	"encoding/json"
	"fmt"
	"testing"

	"pg002/model"
)

func TestDeleteBillIsolation(t *testing.T) {
	r, db := newTestRouter(t)
	a, cookie := registerAndLogin(t, r)
	b, otherCookie := registerAndLogin(t, r)
	var book model.Book
	if err := db.Where("user_id = ?", a).First(&book).Error; err != nil {
		t.Fatal(err)
	}
	category := model.Category{UserID: &a, Name: "午餐", Type: 2}
	if err := db.Create(&category).Error; err != nil {
		t.Fatal(err)
	}
	bills := []model.Bill{
		{BookID: book.ID, CategoryID: category.ID, Type: 2, Amount: 2500, Date: "2026-12-24"},
		{BookID: book.ID, CategoryID: category.ID, Type: 2, Amount: 3000, Date: "2026-12-25"},
	}
	if err := db.Create(&bills).Error; err != nil {
		t.Fatal(err)
	}
	path := fmt.Sprintf("bills/%d", bills[0].ID)
	// B 伪造 A 的用户编号，不能删除 A 的账单。
	authRequest(t, r, "DELETE", fmt.Sprintf("%s?user_id=%d", path, a), otherCookie, 404)
	authRequest(t, r, "DELETE", fmt.Sprintf("%s?user_id=%d", path, b), cookie, 204)
	authRequest(t, r, "DELETE", path, cookie, 404)
	var remaining []model.Bill
	if err := db.Where("book_id = ?", book.ID).Find(&remaining).Error; err != nil {
		t.Fatal(err)
	}
	if len(remaining) != 1 || remaining[0].ID != bills[1].ID {
		t.Fatalf("只应保留同账本中的另一笔账单，实际为 %+v", remaining)
	}
}

func TestCreateBillIsolation(t *testing.T) {
	r, db := newTestRouter(t)
	a, cookie := registerAndLogin(t, r)
	b, _ := registerAndLogin(t, r)
	var own, other model.Book
	if err := db.Where("user_id = ?", a).First(&own).Error; err != nil {
		t.Fatal(err)
	}
	if err := db.Where("user_id = ?", b).First(&other).Error; err != nil {
		t.Fatal(err)
	}
	ownPath := fmt.Sprintf("books/%d/bills?user_id=%d", own.ID, b)
	if w := authRequest(t, r, "GET", ownPath, cookie, 200); w.Body.String() != "[]" {
		t.Fatalf("空账本应返回 []，实际为 %s", w.Body.String())
	}
	authRequest(t, r, "GET", fmt.Sprintf("books/%d/bills", other.ID), cookie, 404)
	categories := []model.Category{
		{UserID: &a, Name: "午餐", Type: 2},
		{UserID: &b, Name: "交通", Type: 2},
		{UserID: &a, Name: "工资", Type: 1},
	}
	if err := db.Create(&categories).Error; err != nil {
		t.Fatal(err)
	}
	// 即使请求体指定了 B，登录身份仍然是 A。
	post := func(bookID, categoryID uint, want int) []byte {
		t.Helper()
		body := fmt.Sprintf(`{"user_id":%d,"book_id":%d,"category_id":%d,"type":2,"amount":2500,"date":"2026-12-24","remark":"午饭"}`, b, bookID, categoryID)
		return requestJSON(t, r, "POST", "bills", cookie, body, want).Body.Bytes()
	}
	post(other.ID, categories[0].ID, 404)
	post(own.ID, categories[1].ID, 404)
	post(own.ID, categories[2].ID, 400)
	var created model.Bill
	if err := json.Unmarshal(post(own.ID, categories[0].ID, 201), &created); err != nil {
		t.Fatal(err)
	}
	var rows []model.Bill
	if err := db.Where("book_id IN ?", []uint{own.ID, other.ID}).Find(&rows).Error; err != nil {
		t.Fatal(err)
	}
	if len(rows) != 1 || rows[0].ID != created.ID || rows[0].BookID != own.ID ||
		rows[0].CategoryID != categories[0].ID || rows[0].Amount != 2500 ||
		rows[0].Type != 2 || rows[0].Remark != "午饭" || created.Date != "2026-12-24" {
		t.Fatalf("应只保存 A 的午饭账单，实际为 %+v", rows)
	}
	w := authRequest(t, r, "GET", ownPath, cookie, 200)
	var listed []model.Bill
	if err := json.Unmarshal(w.Body.Bytes(), &listed); err != nil || len(listed) != 1 ||
		listed[0].ID != created.ID || listed[0].Date != created.Date {
		t.Fatalf("查询结果与创建的账单不一致: %s", w.Body.String())
	}

	t.Run("修改账单时检查原账本和目标账本", func(t *testing.T) {
		target := model.Book{UserID: a, Name: "旅行"}
		if err := db.Create(&target).Error; err != nil {
			t.Fatal(err)
		}
		foreign := model.Bill{BookID: other.ID, CategoryID: categories[1].ID, Type: 2, Amount: 100, Date: "2026-12-24", Remark: "B"}
		if err := db.Create(&foreign).Error; err != nil {
			t.Fatal(err)
		}
		put := func(id, bookID, categoryID uint, want int) {
			t.Helper()
			body := fmt.Sprintf(`{"user_id":%d,"id":%d,"book_id":%d,"category_id":%d,"type":2,"amount":3200,"date":"2026-12-25","remark":""}`, b, foreign.ID, bookID, categoryID)
			requestJSON(t, r, "PUT", fmt.Sprintf("bills/%d", id), cookie, body, want)
		}
		put(foreign.ID, own.ID, categories[0].ID, 404)
		put(created.ID, other.ID, categories[0].ID, 404)
		put(created.ID, target.ID, categories[1].ID, 404)
		put(created.ID, target.ID, categories[2].ID, 400)
		put(created.ID, target.ID, categories[0].ID, 204)
		put(created.ID, target.ID, categories[0].ID, 204)

		var saved, untouched model.Bill
		if err := db.First(&saved, created.ID).Error; err != nil {
			t.Fatal(err)
		}
		if err := db.First(&untouched, foreign.ID).Error; err != nil {
			t.Fatal(err)
		}
		if saved.BookID != target.ID || saved.Amount != 3200 || saved.Remark != "" ||
			untouched.BookID != other.ID || untouched.Amount != 100 || untouched.Remark != "B" {
			t.Fatalf("修改结果异常: A=%+v B=%+v", saved, untouched)
		}
	})
}
