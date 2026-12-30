package handler_test

import (
	"context"
	"encoding/json"
	"errors"
	"net/http/httptest"
	"pg002/handler"
	"pg002/model"
	"pg002/repository"
	"pg002/service"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type recordingCategories struct {
	listedFor             uint
	err                   error
	category              model.Category
	nameTaken             bool
	checkedName           string
	checkedUser, excluded uint
	checkedType           int
	writeErr              error
	writes                int
	findCalls             int
	deletedDuringRename   bool
}

func (r *recordingCategories) NameExists(_ context.Context, userID uint, name string, typ int, excludeID uint) (bool, error) {
	r.checkedUser, r.checkedName, r.checkedType, r.excluded = userID, name, typ, excludeID
	return r.nameTaken, r.err
}

func (r *recordingCategories) FindForUser(_ context.Context, _, _ uint) (model.Category, error) {
	r.findCalls++
	if r.deletedDuringRename && r.findCalls > 1 {
		return model.Category{}, gorm.ErrRecordNotFound
	}
	return r.category, r.err
}

func (r *recordingCategories) Create(_ context.Context, category *model.Category) error {
	r.writes++
	category.ID = 12
	r.category = *category
	return r.writeErr
}

func (r *recordingCategories) Rename(_ context.Context, userID, id uint, name string) (int, error) {
	r.writes++
	if userID != 7 || id != r.category.ID {
		return 0, errors.New("unexpected IDs")
	}
	if r.deletedDuringRename || name == r.category.Name {
		return 0, r.writeErr
	}
	return 1, r.writeErr
}

func (r *recordingCategories) Delete(_ context.Context, userID, id uint) error {
	r.writes++
	if userID != 7 || id != r.category.ID {
		return errors.New("unexpected IDs")
	}
	return r.writeErr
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

func TestCategoryWrites(t *testing.T) {
	owner, other := uint(7), uint(8)
	for _, tc := range []struct {
		name, method, path, body string
		status, writes           int
		setup                    func(*recordingCategories)
	}{
		{"创建忽略传入的用户", "POST", "", `{"name":"  游戏  ","type":2,"user_id":8}`, 201, 1, nil},
		{"缺类型", "POST", "", `{"name":"游戏"}`, 400, 0, nil},
		{"类型错误", "POST", "", `{"name":"游戏","type":3}`, 400, 0, nil},
		{"空白", "POST", "", `{"name":"　 ","type":2}`, 400, 0, nil},
		{"过长", "PATCH", "/2", `{"name":"` + strings.Repeat("樱", 101) + `"}`, 400, 0, nil},
		{"无效ID", "DELETE", "/0", "", 400, 0, nil},
		{"创建重名", "POST", "", `{"name":"游戏","type":2}`, 409, 0, func(r *recordingCategories) { r.nameTaken = true }},
		{"并发创建", "POST", "", `{"name":"游戏","type":2}`, 409, 1, func(r *recordingCategories) { r.writeErr = gorm.ErrDuplicatedKey }},
		{"预查失败", "POST", "", `{"name":"游戏","type":2}`, 500, 0, func(r *recordingCategories) { r.err = errors.New("private DB error") }},
		{"改名忽略传入类型", "PATCH", "/2", `{"name":" 游戏 ","type":1}`, 204, 1, nil},
		{"重复提交", "PATCH", "/2", `{"name":"游戏"}`, 204, 1, func(r *recordingCategories) { r.category.Name = "游戏" }},
		{"并发删除", "PATCH", "/2", `{"name":"游戏"}`, 404, 1, func(r *recordingCategories) { r.deletedDuringRename = true }},
		{"改名重名", "PATCH", "/2", `{"name":"游戏"}`, 409, 0, func(r *recordingCategories) { r.nameTaken = true }},
		{"并发改名", "PATCH", "/2", `{"name":"游戏"}`, 409, 1, func(r *recordingCategories) { r.writeErr = gorm.ErrDuplicatedKey }},
		{"预设只读", "PATCH", "/2", `{"name":"游戏"}`, 404, 0, func(r *recordingCategories) { r.category.UserID = nil }},
		{"他人只读", "PATCH", "/2", `{"name":"游戏"}`, 404, 0, func(r *recordingCategories) { r.category.UserID = &other }},
		{"删除空分类", "DELETE", "/2", "", 204, 1, nil},
		{"删除不存在", "DELETE", "/2", "", 404, 1, func(r *recordingCategories) { r.writeErr = gorm.ErrRecordNotFound }},
		{"非空分类", "DELETE", "/2", "", 409, 1, func(r *recordingCategories) { r.writeErr = repository.ErrCategoryNotEmpty }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			repo := &recordingCategories{category: model.Category{ID: 2, UserID: &owner, Name: "娱乐", Type: 2}}
			if tc.setup != nil {
				tc.setup(repo)
			}
			h := handler.NewCategoryHandler(service.NewCategoryService(repo))
			r := gin.New()
			r.Use(func(c *gin.Context) { c.Set("user", &model.User{ID: owner}) })
			r.POST("/categories", h.Create)
			r.PATCH("/categories/:id", h.Rename)
			r.DELETE("/categories/:id", h.Delete)
			w := httptest.NewRecorder()
			r.ServeHTTP(w, httptest.NewRequest(tc.method, "/categories"+tc.path, strings.NewReader(tc.body)))
			if w.Code != tc.status || repo.writes != tc.writes || strings.Contains(w.Body.String(), "private DB error") {
				t.Fatalf("status=%d writes=%d body=%s", w.Code, repo.writes, w.Body.String())
			}
			if tc.status == 204 && w.Body.Len() != 0 {
				t.Fatal("204 应无响应体")
			}
			if repo.checkedName != "" {
				var exclude uint
				if tc.method == "PATCH" {
					exclude = 2
				}
				if repo.checkedUser != owner || repo.checkedType != 2 || repo.checkedName != "游戏" || repo.excluded != exclude {
					t.Fatalf("重名校验参数异常: %+v", repo)
				}
			}
			if tc.status == 201 {
				var got model.Category
				if json.Unmarshal(w.Body.Bytes(), &got) != nil || got.ID != 12 || got.UserID == nil || *got.UserID != owner || got.Name != "游戏" || got.Type != 2 {
					t.Fatal(w.Body.String())
				}
			}
		})
	}
}
