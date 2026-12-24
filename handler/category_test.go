package handler_test

import (
	"context"
	"encoding/json"
	"errors"
	"net/http/httptest"
	"pg002/handler"
	"pg002/model"
	"pg002/service"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
)

type recordingCategories struct {
	listedFor uint
	err       error
}

func (r *recordingCategories) ListByUserID(_ context.Context, userID uint) ([]model.Category, error) {
	r.listedFor = userID
	if r.err != nil {
		return nil, r.err
	}
	return []model.Category{
		{ID: 1, Name: "餐饮美食", Type: 2},
		{ID: 2, Name: "实习工资", Type: 1, UserID: &userID},
	}, nil
}

func TestCategoryList(t *testing.T) {
	repo := &recordingCategories{}
	h := handler.NewCategoryHandler(service.NewCategoryService(repo))
	r := gin.New()
	r.GET("/categories", func(c *gin.Context) {
		c.Set("user", &model.User{ID: 7})
	}, h.List)

	w := httptest.NewRecorder()
	r.ServeHTTP(w, httptest.NewRequest("GET", "/categories?user_id=8", nil))
	if w.Code != 200 || repo.listedFor != 7 {
		t.Fatalf("期望查询登录用户 7，实际用户 %d，状态码 %d", repo.listedFor, w.Code)
	}
	var got []model.Category
	if err := json.Unmarshal(w.Body.Bytes(), &got); err != nil {
		t.Fatal(err)
	}
	if len(got) != 2 || got[0].UserID != nil || got[1].UserID == nil || *got[1].UserID != 7 {
		t.Fatalf("分类列表异常: %s", w.Body.String())
	}

	repo.err = errors.New("database unavailable")
	w = httptest.NewRecorder()
	r.ServeHTTP(w, httptest.NewRequest("GET", "/categories", nil))
	if w.Code != 500 || strings.Contains(w.Body.String(), repo.err.Error()) {
		t.Fatalf("数据库异常处理错误: %d %s", w.Code, w.Body.String())
	}
}
