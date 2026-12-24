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
	calls       int
	updated     *model.Bill
	updateUser  uint
	deleted     bool
	deleteCalls int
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

func (s *listBillsStore) ListByBookID(_ context.Context, userID, bookID uint) ([]model.Bill, error) {
	s.calls++
	if userID != 7 {
		return nil, errors.New("错误的用户身份")
	}
	switch bookID {
	case 21:
		return []model.Bill{{ID: 42, BookID: 21}}, nil
	case 24:
		return nil, errors.New("internal database error")
	default:
		return nil, nil
	}
}

func (s *listBillsStore) ExistsForUser(_ context.Context, userID, bookID uint) (bool, error) {
	return userID == 7 && bookID == 22, nil
}

func TestBillListHTTP(t *testing.T) {
	store := &listBillsStore{}
	h := handler.NewBillHandler(service.NewBillService(store, store, nil))
	r := gin.New()
	r.GET("/books/:id/bills", func(c *gin.Context) {
		c.Set("user", &model.User{ID: 7})
	}, h.List)
	for _, tc := range []struct {
		id     string
		status int
		body   string
	}{
		{"21", 200, `"id":42`},
		{"22", 200, "[]"},
		{"23", 404, "账本不存在"},
		{"24", 500, "账单操作失败"},
		{"0", 400, "账本编号无效"},
		{"abc", 400, "账本编号无效"},
	} {
		t.Run(tc.id, func(t *testing.T) {
			before := store.calls
			w := httptest.NewRecorder()
			r.ServeHTTP(w, httptest.NewRequest("GET", "/books/"+tc.id+"/bills?user_id=8", nil))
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
