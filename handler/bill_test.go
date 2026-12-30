package handler_test

import (
	"context"
	"errors"
	"net/http/httptest"
	"strings"
	"testing"

	"pg002/handler"
	"pg002/model"
	"pg002/service"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type listBillsStore struct {
	query       model.BillQuery
	calls       int
	updated     *model.Bill
	updateUser  uint
	deleted     bool
	deleteCalls int
}

func (s *listBillsStore) MonthlyStatistics(_ context.Context, userID, bookID uint, start, end string) (model.MonthlyStatistics, error) {
	s.calls++
	if userID != 7 || start != "2024-02-01" || end != "2024-03-01" || bookID == 24 {
		return model.MonthlyStatistics{}, errors.New("internal database error")
	}
	if bookID == 21 {
		return model.MonthlyStatistics{Income: 500, Expense: 200, BillCount: 2}, nil
	}
	return model.MonthlyStatistics{}, nil
}

func (s *listBillsStore) CategoryStatistics(_ context.Context, userID, bookID uint, start, end string) ([]model.CategoryStatistics, error) {
	s.calls++
	if userID != 7 || start != "2024-02-01" || end != "2024-03-01" || bookID == 24 {
		return nil, errors.New("internal database error")
	}
	if bookID == 21 {
		return []model.CategoryStatistics{{CategoryID: 3, Name: "餐饮", Total: 5000, BillCount: 2}}, nil
	}
	return nil, nil
}

func (s *listBillsStore) TrendStatistics(_ context.Context, userID, bookID uint, start, end string, daily bool) ([]model.TrendPoint, error) {
	s.calls++
	if userID != 7 || end != "2024-03-01" || bookID == 24 {
		return nil, errors.New("internal database error")
	}
	if bookID != 21 {
		return nil, nil
	}
	if daily {
		return []model.TrendPoint{{Date: "2024-02-29", Income: 500}}, nil
	}
	return []model.TrendPoint{{Date: start[:7], Expense: 200}}, nil
}

func TestTrendStatisticsHTTP(t *testing.T) {
	store := &listBillsStore{}
	h := handler.NewBillHandler(service.NewBillService(store, store, nil))
	r := gin.New()
	r.GET("/books/:id/statistics/trend", func(c *gin.Context) {
		c.Set("user", &model.User{ID: 7})
	}, h.TrendStatistics)
	for _, tc := range []struct {
		id, query string
		status    int
		body      string
	}{
		{"21", "month=2024-02", 200, `[{"date":"2023-09","income":0,"expense":200}`},
		{"21", "month=2024-02&range=12", 200, `[{"date":"2023-03","income":0,"expense":200}`},
		{"21", "month=2024-02&range=0", 200, `{"date":"2024-02-29","income":500,"expense":0}]`},
		{"22", "month=2024-02&range=6", 200, `[{"date":"2023-09","income":0,"expense":0}`},
		{"23", "month=2024-02", 404, "账本不存在"},
		{"24", "month=2024-02", 500, "账单操作失败"},
		{"0", "month=2024-02", 400, "账本编号无效"},
		{"21", "range=6", 400, "日期格式错误"},
		{"21", "month=2024-2", 400, "日期格式错误"},
		{"21", "month=2024-02&range=", 400, "趋势范围"},
		{"21", "month=2024-02&range=abc", 400, "趋势范围"},
		{"21", "month=2024-02&range=-1", 400, "趋势范围"},
		{"21", "month=2024-02&range=3", 400, "趋势范围"},
	} {
		before := store.calls
		w := httptest.NewRecorder()
		path := "/books/" + tc.id + "/statistics/trend?user_id=8&" + tc.query
		r.ServeHTTP(w, httptest.NewRequest("GET", path, nil))
		if w.Code != tc.status || !strings.Contains(w.Body.String(), tc.body) ||
			strings.Contains(w.Body.String(), "internal database error") || (tc.status == 400 && store.calls != before) {
			t.Fatalf("%s: %d %s", path, w.Code, w.Body.String())
		}
	}
}

func TestCategoryStatisticsHTTP(t *testing.T) {
	store := &listBillsStore{}
	h := handler.NewBillHandler(service.NewBillService(store, store, nil))
	r := gin.New()
	r.GET("/books/:id/statistics/categories", func(c *gin.Context) {
		c.Set("user", &model.User{ID: 7})
	}, h.CategoryStatistics)
	for _, tc := range []struct {
		id, month string
		status    int
		body      string
	}{
		{"21", "2024-02", 200, `[{"category_id":3,"name":"餐饮","total":5000,"bill_count":2}]`},
		{"22", "2024-02", 200, "[]"},
		{"23", "2024-02", 404, "账本不存在"},
		{"24", "2024-02", 500, "账单操作失败"},
		{"0", "2024-02", 400, "账本编号无效"},
		{"21", "", 400, "日期格式错误"},
		{"21", "2024-13", 400, "日期格式错误"},
	} {
		before := store.calls
		w := httptest.NewRecorder()
		path := "/books/" + tc.id + "/statistics/categories?user_id=8&month=" + tc.month
		r.ServeHTTP(w, httptest.NewRequest("GET", path, nil))
		if w.Code != tc.status || !strings.Contains(w.Body.String(), tc.body) || (tc.status == 400 && store.calls != before) {
			t.Fatalf("%s: %d %s", path, w.Code, w.Body.String())
		}
	}
}

func TestMonthlyStatisticsHTTP(t *testing.T) {
	store := &listBillsStore{}
	h := handler.NewBillHandler(service.NewBillService(store, store, nil))
	r := gin.New()
	r.GET("/books/:id/statistics/monthly", func(c *gin.Context) {
		c.Set("user", &model.User{ID: 7})
	}, h.MonthlyStatistics)
	for _, tc := range []struct {
		id, month string
		status    int
		body      string
	}{
		{"21", "2024-02", 200, `{"income":500,"expense":200,"balance":300,"bill_count":2}`},
		{"22", "2024-02", 200, `{"income":0,"expense":0,"balance":0,"bill_count":0}`},
		{"23", "2024-02", 404, "账本不存在"},
		{"24", "2024-02", 500, "账单操作失败"},
		{"0", "2024-02", 400, "账本编号无效"},
		{"21", "", 400, "日期格式错误"},
		{"21", "2024-13", 400, "日期格式错误"},
	} {
		before := store.calls
		w := httptest.NewRecorder()
		path := "/books/" + tc.id + "/statistics/monthly?user_id=8&month=" + tc.month
		r.ServeHTTP(w, httptest.NewRequest("GET", path, nil))
		if w.Code != tc.status || !strings.Contains(w.Body.String(), tc.body) || (tc.status == 400 && store.calls != before) {
			t.Fatalf("%s: %d %s", path, w.Code, w.Body.String())
		}
	}
}

func (s *listBillsStore) Delete(_ context.Context, userID, billID uint) error {
	s.deleteCalls++
	if userID != 7 {
		return errors.New("登录身份错误")
	}
	if billID == 44 {
		return errors.New("internal database error")
	}
	if billID != 42 || s.deleted {
		return gorm.ErrRecordNotFound
	}
	s.deleted = true
	return nil
}

func TestBillDeleteHTTP(t *testing.T) {
	store := &listBillsStore{}
	h := handler.NewBillHandler(service.NewBillService(store, nil, nil))
	r := gin.New()
	r.DELETE("/bills/:id", func(c *gin.Context) {
		c.Set("user", &model.User{ID: 7})
	}, h.Delete)
	for _, tc := range []struct {
		id     string
		status int
	}{
		{"0", 400}, {"abc", 400}, {"-1", 400},
		{"43", 404}, {"44", 500}, {"42", 204}, {"42", 404},
	} {
		before := store.deleteCalls
		w := httptest.NewRecorder()
		r.ServeHTTP(w, httptest.NewRequest("DELETE", "/bills/"+tc.id+"?user_id=8&id=43", nil))
		if w.Code != tc.status || (tc.status == 204 && w.Body.Len() != 0) || strings.Contains(w.Body.String(), "internal database error") {
			t.Fatalf("删除 %s 预期 %d，实际 %d %s", tc.id, tc.status, w.Code, w.Body.String())
		}
		if tc.status == 400 && store.deleteCalls != before {
			t.Fatal("无效编号不应触发删除")
		}
	}
}

func (s *listBillsStore) FindForUser(_ context.Context, userID, categoryID uint) (model.Category, error) {
	if userID != 7 || categoryID != 1 {
		return model.Category{}, errors.New("分类查询参数错误")
	}
	return model.Category{ID: 1, Type: 2}, nil
}

func (s *listBillsStore) Update(_ context.Context, userID uint, bill *model.Bill) (int64, error) {
	s.updated, s.updateUser = bill, userID
	if bill.ID == 42 {
		return 1, nil
	}
	return 0, nil
}

func (s *listBillsStore) BillExistsForUser(_ context.Context, userID, billID uint) (bool, error) {
	return userID == 7 && billID == 43, nil
}

func (s *listBillsStore) Create(context.Context, *model.Bill) error {
	panic("查询账单时不应写入")
}

func (s *listBillsStore) ListByBookID(_ context.Context, userID, bookID uint, q model.BillQuery) ([]model.Bill, int64, error) {
	s.query = q
	s.calls++
	if userID != 7 {
		return nil, 0, errors.New("错误的用户身份")
	}
	switch bookID {
	case 21:
		if q.Page == 2 && q.PageSize == 5 {
			return []model.Bill{}, 1, nil
		}
		return []model.Bill{{ID: 42, BookID: 21}}, 1, nil
	case 24:
		return nil, 0, errors.New("internal database error")
	default:
		return nil, 0, nil
	}
}

func (s *listBillsStore) ExistsForUser(_ context.Context, userID, bookID uint) (bool, error) {
	return userID == 7 && bookID == 22, nil
}

func TestBillListQuery(t *testing.T) {
	for _, tc := range []struct {
		query      string
		page, size int
	}{
		{"", 1, 10},
		{"page=3", 3, 10},
		{"page_size=100", 1, 100},
		{"page=2&page_size=5", 2, 5},
		{"page=0", 0, 0},
		{"page=-1", 0, 0},
		{"page=abc", 0, 0},
		{"page_size=0", 0, 0},
		{"page_size=101", 0, 0},
	} {
		t.Run(tc.query, func(t *testing.T) {
			c, _ := gin.CreateTestContext(httptest.NewRecorder())
			c.Request = httptest.NewRequest("GET", "/books/21/bills?"+tc.query, nil)
			var q handler.BillListQuery
			err := c.ShouldBindQuery(&q)
			if tc.page == 0 {
				if err == nil {
					t.Fatalf("应拒绝无效参数 %q", tc.query)
				}
				return
			}
			if err != nil || q.Page != tc.page || q.PageSize != tc.size {
				t.Fatalf("期望第 %d 页，每页 %d 条，实际 %+v，错误 %v", tc.page, tc.size, q, err)
			}
		})
	}
}

func TestBillListHTTP(t *testing.T) {
	store := &listBillsStore{}
	h := handler.NewBillHandler(service.NewBillService(store, store, nil))
	r := gin.New()
	r.GET("/books/:id/bills", func(c *gin.Context) {
		c.Set("user", &model.User{ID: 7})
	}, h.List)
	for _, query := range []string{
		"page=0", "page_size=101", "page_size=0", "page=9223372036854775807&page_size=2",
		"type=3", "category_id=-1", "min_amount=-1", "max_amount=-1", "min_amount=10&max_amount=0",
		"start_date=2026-02-29", "end_date=abc", "start_date=2026-12-02&end_date=2026-12-01",
		"sort=remark", "sort=amount%20desc", "order=up", "order=desc%2Cid",
	} {
		w := httptest.NewRecorder()
		r.ServeHTTP(w, httptest.NewRequest("GET", "/books/21/bills?"+query, nil))
		if w.Code != 400 || store.calls != 0 {
			t.Fatalf("无效查询参数 %s 应在查询前被拒绝，实际 %d", query, w.Code)
		}
	}
	w := httptest.NewRecorder()
	r.ServeHTTP(w, httptest.NewRequest("GET", "/books/21/bills?page=2&page_size=5&type=2&category_id=3&start_date=2026-12-01&end_date=2026-12-31&min_amount=0&max_amount=5000&keyword=午饭&sort=amount&order=asc", nil))
	q := store.query
	if q.Sort != "amount" || q.Order != "asc" {
		t.Fatalf("排序参数传递错误: %+v", q)
	}
	if q.Type != 2 || q.CategoryID != 3 || q.StartDate != "2026-12-01" || q.EndDate != "2026-12-31" ||
		q.MinAmount == nil || *q.MinAmount != 0 || q.MaxAmount == nil || *q.MaxAmount != 5000 || q.Keyword != "午饭" {
		t.Fatalf("筛选参数传递错误: %+v", q)
	}
	if w.Code != 200 || w.Body.String() != `{"items":[],"total":1,"page":2,"page_size":5}` {
		t.Fatalf("超出末页的响应异常: %d %s", w.Code, w.Body.String())
	}
	for _, tc := range []struct {
		id     string
		status int
		body   string
	}{
		{"21", 200, `"id":42`},
		{"22", 200, `{"items":[],"total":0,"page":1,"page_size":10}`},
		{"23", 404, "账本不存在"},
		{"24", 500, "账单操作失败"},
		{"0", 400, "账本编号无效"},
		{"abc", 400, "账本编号无效"},
	} {
		t.Run(tc.id, func(t *testing.T) {
			before := store.calls
			w := httptest.NewRecorder()
			r.ServeHTTP(w, httptest.NewRequest("GET", "/books/"+tc.id+"/bills?user_id=8", nil))
			if tc.status == 200 && (store.query.Sort != "date" || store.query.Order != "desc") {
				t.Fatalf("默认排序应为日期倒序: %+v", store.query)
			}
			body := w.Body.String()
			if w.Code != tc.status || !strings.Contains(body, tc.body) || strings.Contains(body, "internal database error") {
				t.Fatalf("状态码 %d，响应 %s", w.Code, body)
			}
			if tc.status == 400 && store.calls != before {
				t.Fatal("非法编号不应触发数据库查询")
			}
		})
	}
}

func TestBillUpdateHTTP(t *testing.T) {
	const body = `{"user_id":8,"id":999,"book_id":22,"category_id":1,"type":2,"amount":3200,"date":"2026-12-24","remark":""}`
	for _, tc := range []struct {
		id, payload string
		status      int
	}{
		{"42", body, 204},
		{"43", body, 204},
		{"44", body, 404},
		{"0", body, 400},
		{"abc", body, 400},
		{"42", `{"remark":"missing fields"}`, 400},
	} {
		t.Run(tc.id, func(t *testing.T) {
			store := &listBillsStore{}
			h := handler.NewBillHandler(service.NewBillService(store, store, store))
			r := gin.New()
			r.PUT("/bills/:id", func(c *gin.Context) {
				c.Set("user", &model.User{ID: 7})
			}, h.Update)
			w := httptest.NewRecorder()
			r.ServeHTTP(w, httptest.NewRequest("PUT", "/bills/"+tc.id, strings.NewReader(tc.payload)))
			if w.Code != tc.status || (tc.status == 204 && w.Body.Len() != 0) {
				t.Fatalf("状态码 %d，响应 %s", w.Code, w.Body.String())
			}
			if tc.status == 400 && store.updated != nil {
				t.Fatal("非法请求不应写入")
			}
			if tc.status == 204 && (store.updateUser != 7 || store.updated == nil ||
				store.updated.ID == 999 || store.updated.Amount != 3200 || store.updated.Remark != "") {
				t.Fatalf("错误的用户或账单: %+v", store)
			}
		})
	}
}
