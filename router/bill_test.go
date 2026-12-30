package router_test

import (
	"encoding/json"
	"fmt"
	"slices"
	"testing"

	"pg002/handler"
	"pg002/model"
)

func TestTrendStatisticsIsolation(t *testing.T) {
	r, db := newTestRouter(t)
	userID, cookie := registerAndLogin(t, r)
	_, otherCookie := registerAndLogin(t, r)
	var book model.Book
	if err := db.Where("user_id = ?", userID).First(&book).Error; err != nil {
		t.Fatal(err)
	}
	secondBook := model.Book{UserID: userID, Name: "旅行"}
	if err := db.Create(&secondBook).Error; err != nil {
		t.Fatal(err)
	}
	categories := []model.Category{
		{UserID: &userID, Name: "工资", Type: 1},
		{UserID: &userID, Name: "午餐", Type: 2},
	}
	if err := db.Create(&categories).Error; err != nil {
		t.Fatal(err)
	}
	income, expense := categories[0].ID, categories[1].ID
	rows := []model.Bill{
		{BookID: book.ID, CategoryID: expense, Type: 2, Amount: 800, Date: "2023-08-31"},
		{BookID: book.ID, CategoryID: income, Type: 1, Amount: 400, Date: "2023-09-01"},
		{BookID: book.ID, CategoryID: expense, Type: 2, Amount: 125, Date: "2023-12-31"},
		{BookID: book.ID, CategoryID: income, Type: 1, Amount: 5000, Date: "2024-02-01"},
		{BookID: book.ID, CategoryID: expense, Type: 2, Amount: 100, Date: "2024-02-01"},
		{BookID: book.ID, CategoryID: expense, Type: 2, Amount: 250, Date: "2024-02-01"},
		{BookID: book.ID, CategoryID: expense, Type: 2, Amount: 75, Date: "2024-02-29"},
		{BookID: book.ID, CategoryID: income, Type: 1, Amount: 900, Date: "2024-03-01"},
		{BookID: secondBook.ID, CategoryID: income, Type: 1, Amount: 999, Date: "2024-02-01"},
	}
	if err := db.Create(&rows).Error; err != nil {
		t.Fatal(err)
	}
	path := fmt.Sprintf("books/%d/statistics/trend?user_id=%d&month=", book.ID, userID)
	authRequest(t, r, "GET", path+"2024-02&range=6", otherCookie, 404)
	authRequest(t, r, "GET", path+"2025-02&range=0", otherCookie, 404)

	wantDaily := make([]model.TrendPoint, 29)
	for i := range wantDaily {
		wantDaily[i].Date = fmt.Sprintf("2024-02-%02d", i+1)
	}
	wantDaily[0].Income, wantDaily[0].Expense = 5000, 350
	wantDaily[28].Expense = 75
	wantMonthly := []model.TrendPoint{
		{Date: "2023-09", Income: 400}, {Date: "2023-10"}, {Date: "2023-11"},
		{Date: "2023-12", Expense: 125}, {Date: "2024-01"}, {Date: "2024-02", Income: 5000, Expense: 425},
	}
	wantYear := append([]model.TrendPoint{
		{Date: "2023-03"}, {Date: "2023-04"}, {Date: "2023-05"},
		{Date: "2023-06"}, {Date: "2023-07"}, {Date: "2023-08", Expense: 800},
	}, wantMonthly...)
	for query, want := range map[string][]model.TrendPoint{
		"2024-02&range=0":  wantDaily,
		"2024-02&range=6":  wantMonthly,
		"2024-02&range=12": wantYear,
		"2025-02": {
			{Date: "2024-09"}, {Date: "2024-10"}, {Date: "2024-11"},
			{Date: "2024-12"}, {Date: "2025-01"}, {Date: "2025-02"},
		},
	} {
		w := authRequest(t, r, "GET", path+query, cookie, 200)
		var got []model.TrendPoint
		if err := json.Unmarshal(w.Body.Bytes(), &got); err != nil || !slices.Equal(got, want) {
			t.Fatalf("%s 应为 %+v，实际为 %s", query, want, w.Body.String())
		}
	}
}

func TestMonthlyStatisticsIsolation(t *testing.T) {
	r, db := newTestRouter(t)
	userID, cookie := registerAndLogin(t, r)
	_, otherCookie := registerAndLogin(t, r)
	var book model.Book
	if err := db.Where("user_id = ?", userID).First(&book).Error; err != nil {
		t.Fatal(err)
	}
	categories := []model.Category{
		{UserID: &userID, Name: "工资", Type: 1},
		{UserID: &userID, Name: "午餐", Type: 2},
	}
	if err := db.Create(&categories).Error; err != nil {
		t.Fatal(err)
	}
	rows := []model.Bill{
		{BookID: book.ID, CategoryID: categories[0].ID, Type: 1, Amount: 5000, Date: "2024-02-01"},
		{BookID: book.ID, CategoryID: categories[1].ID, Type: 2, Amount: 1250, Date: "2024-02-29"},
		{BookID: book.ID, CategoryID: categories[1].ID, Type: 2, Amount: 300, Date: "2024-03-01"},
	}
	if err := db.Create(&rows).Error; err != nil {
		t.Fatal(err)
	}
	path := fmt.Sprintf("books/%d/statistics/monthly?user_id=%d&month=", book.ID, userID)
	authRequest(t, r, "GET", path+"2024-02", otherCookie, 404)
	for month, want := range map[string]model.MonthlyStatistics{
		"2024-01": {},
		"2024-02": {Income: 5000, Expense: 1250, Balance: 3750, BillCount: 2},
		"2024-03": {Expense: 300, Balance: -300, BillCount: 1},
	} {
		w := authRequest(t, r, "GET", path+month, cookie, 200)
		var got model.MonthlyStatistics
		if err := json.Unmarshal(w.Body.Bytes(), &got); err != nil || got != want {
			t.Fatalf("%s 应为 %+v，实际为 %s", month, want, w.Body.String())
		}
	}
}

func TestCategoryStatisticsIsolation(t *testing.T) {
	r, db := newTestRouter(t)
	userID, cookie := registerAndLogin(t, r)
	_, otherCookie := registerAndLogin(t, r)
	var book model.Book
	if err := db.Where("user_id = ?", userID).First(&book).Error; err != nil {
		t.Fatal(err)
	}
	categories := []model.Category{
		{UserID: &userID, Name: "工资", Type: 1},
		{UserID: &userID, Name: "交通", Type: 2},
		{UserID: &userID, Name: "餐饮", Type: 2},
	}
	if err := db.Create(&categories).Error; err != nil {
		t.Fatal(err)
	}
	rows := []model.Bill{
		{BookID: book.ID, CategoryID: categories[0].ID, Type: 1, Amount: 5000, Date: "2024-02-01"},
		{BookID: book.ID, CategoryID: categories[1].ID, Type: 2, Amount: 800, Date: "2024-02-05"},
		{BookID: book.ID, CategoryID: categories[2].ID, Type: 2, Amount: 600, Date: "2024-02-01"},
		{BookID: book.ID, CategoryID: categories[2].ID, Type: 2, Amount: 700, Date: "2024-02-29"},
		{BookID: book.ID, CategoryID: categories[0].ID, Type: 1, Amount: 300, Date: "2024-01-31"},
		{BookID: book.ID, CategoryID: categories[1].ID, Type: 2, Amount: 900, Date: "2024-03-01"},
	}
	if err := db.Create(&rows).Error; err != nil {
		t.Fatal(err)
	}
	path := fmt.Sprintf("books/%d/statistics/categories?user_id=%d&month=", book.ID, userID)
	authRequest(t, r, "GET", path+"2024-02", otherCookie, 404)
	if w := authRequest(t, r, "GET", path+"2024-01", cookie, 200); w.Body.String() != "[]" {
		t.Fatalf("只有收入时应返回空数组: %s", w.Body.String())
	}
	w := authRequest(t, r, "GET", path+"2024-02", cookie, 200)
	want := []model.CategoryStatistics{
		{CategoryID: categories[2].ID, Name: "餐饮", Total: 1300, BillCount: 2},
		{CategoryID: categories[1].ID, Name: "交通", Total: 800, BillCount: 1},
	}
	var got []model.CategoryStatistics
	if err := json.Unmarshal(w.Body.Bytes(), &got); err != nil || !slices.Equal(got, want) {
		t.Fatalf("分类汇总应为 %+v，实际为 %s", want, w.Body.String())
	}
}

func TestBillAmountSortAcrossPages(t *testing.T) {
	r, db := newTestRouter(t)
	userID, cookie := registerAndLogin(t, r)
	var book model.Book
	if err := db.Where("user_id = ?", userID).First(&book).Error; err != nil {
		t.Fatal(err)
	}
	category := model.Category{UserID: &userID, Name: "午餐", Type: 2}
	if err := db.Create(&category).Error; err != nil {
		t.Fatal(err)
	}
	// 两笔同金额账单分处两页，日期顺序与 ID 顺序相反。
	rows := []model.Bill{
		{BookID: book.ID, CategoryID: category.ID, Type: 2, Amount: 500, Date: "2026-12-03"},
		{BookID: book.ID, CategoryID: category.ID, Type: 2, Amount: 100, Date: "2026-12-02"},
		{BookID: book.ID, CategoryID: category.ID, Type: 2, Amount: 500, Date: "2026-12-01"},
	}
	if err := db.Create(&rows).Error; err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		order string
		want  []uint
	}{
		{"asc", []uint{rows[1].ID, rows[0].ID, rows[2].ID}},
		{"desc", []uint{rows[2].ID, rows[0].ID, rows[1].ID}},
	} {
		for i, id := range tc.want {
			path := fmt.Sprintf("books/%d/bills?sort=amount&order=%s&page=%d&page_size=1", book.ID, tc.order, i+1)
			w := authRequest(t, r, "GET", path, cookie, 200)
			var got handler.BillListResponse
			if err := json.Unmarshal(w.Body.Bytes(), &got); err != nil || got.Total != 3 ||
				len(got.Items) != 1 || got.Items[0].ID != id {
				t.Fatalf("%s 预期账单 %d，实际 %s", path, id, w.Body.String())
			}
		}
	}
}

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
	var empty handler.BillListResponse
	if w := authRequest(t, r, "GET", ownPath, cookie, 200); json.Unmarshal(w.Body.Bytes(), &empty) != nil ||
		empty.Items == nil || len(empty.Items) != 0 || empty.Total != 0 || empty.Page != 1 || empty.PageSize != 10 {
		t.Fatalf("空账本分页异常: %s", w.Body.String())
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
	var listed handler.BillListResponse
	if err := json.Unmarshal(w.Body.Bytes(), &listed); err != nil || len(listed.Items) != 1 || listed.Total != 1 ||
		listed.Items[0].ID != created.ID || listed.Items[0].Date != created.Date {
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
