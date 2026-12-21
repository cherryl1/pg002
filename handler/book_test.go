package handler_test

import (
	"context"
	"errors"
	"net/http/httptest"
	"pg002/handler"
	"pg002/model"
	"pg002/service"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// 记录传给仓库的参数，不连接数据库。
type recordingBooks struct {
	created                  model.Book
	listedFor                uint
	createErr                error
	renamed                  model.Book
	rows                     int
	renameErr                error
	checkedUser, checkedBook uint
	exists                   bool
	checkErr                 error
	deleteErr                error
	deleteUser, deleteBook   uint
}

func (r *recordingBooks) Delete(_ context.Context, userID, bookID uint) error {
	r.deleteUser, r.deleteBook = userID, bookID
	return r.deleteErr
}

func TestDeleteBook(t *testing.T) {
	for _, tc := range []struct {
		name string
		id   string
		err  error
		want int
	}{
		{"空账本", "21", nil, 204},
		{"账本不存在或属于别人", "21", gorm.ErrRecordNotFound, 404},
		{"最后一个账本", "21", service.ErrLastBook, 409},
		{"还有账单", "21", service.ErrBookNotEmpty, 409},
		{"数据库异常", "21", errors.New("查询失败"), 500},
		{"非法编号", "0", nil, 400},
	} {
		t.Run(tc.name, func(t *testing.T) {
			repo := &recordingBooks{deleteErr: tc.err}
			h := handler.NewBookHandler(service.NewBookService(repo))
			r := gin.New()
			r.DELETE("/books/:id", func(c *gin.Context) {
				c.Set("user", &model.User{ID: 7})
			}, h.Delete)
			w := httptest.NewRecorder()
			req := httptest.NewRequest("DELETE", "/books/"+tc.id+"?user_id=8", nil)
			r.ServeHTTP(w, req)
			if w.Code != tc.want {
				t.Fatalf("HTTP 状态码 = %d，期望 %d", w.Code, tc.want)
			}
			if tc.want == 400 {
				if repo.deleteUser != 0 {
					t.Fatal("非法编号不应调用仓库")
				}
			} else if repo.deleteUser != 7 || repo.deleteBook != 21 {
				t.Fatalf("删除参数错误: user=%d book=%d", repo.deleteUser, repo.deleteBook)
			}
		})
	}
}

func (r *recordingBooks) Create(_ context.Context, book *model.Book) error {
	r.created = *book
	return r.createErr
}

func (r *recordingBooks) ListByUserID(_ context.Context, userID uint) ([]model.Book, error) {
	r.listedFor = userID
	return []model.Book{}, nil
}

func (r *recordingBooks) Rename(_ context.Context, userID, bookID uint, name string) (int, error) {
	r.renamed = model.Book{ID: bookID, UserID: userID, Name: name}
	return r.rows, r.renameErr
}

func (r *recordingBooks) ExistsForUser(_ context.Context, userID, bookID uint) (bool, error) {
	r.checkedUser, r.checkedBook = userID, bookID
	return r.exists, r.checkErr
}

func TestRenameBook(t *testing.T) {
	dbErr := errors.New("数据库连接失败")
	for _, tc := range []struct {
		name       string
		repo       recordingBooks
		want       int
		checkOwner bool
	}{
		{"修改成功", recordingBooks{rows: 1}, 204, false},
		{"重复提交原名", recordingBooks{rows: 0, exists: true}, 204, true},
		{"账本不存在或属于别人", recordingBooks{rows: 0, exists: false}, 404, true},
		{"与另一本账本重名", recordingBooks{renameErr: gorm.ErrDuplicatedKey}, 409, false},
		{"更新失败", recordingBooks{renameErr: dbErr}, 500, false},
		{"检查归属失败", recordingBooks{checkErr: dbErr}, 500, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			repo := &tc.repo
			h := handler.NewBookHandler(service.NewBookService(repo))
			r := gin.New()
			r.PATCH("/books/:id", func(c *gin.Context) {
				c.Set("user", &model.User{ID: 7})
			}, h.Rename)
			w := httptest.NewRecorder()
			body := `{"user_id":8,"id":99,"name":" 旅行 "}`
			r.ServeHTTP(w, httptest.NewRequest("PATCH", "/books/21", strings.NewReader(body)))
			if w.Code != tc.want {
				t.Fatalf("HTTP 状态码 = %d，期望 %d", w.Code, tc.want)
			}
			if repo.renamed.UserID != 7 || repo.renamed.ID != 21 || repo.renamed.Name != "旅行" {
				t.Fatalf("更新参数错误: %+v", repo.renamed)
			}
			if tc.checkOwner {
				if repo.checkedUser != 7 || repo.checkedBook != 21 {
					t.Fatalf("检查归属时应使用用户 7 和账本 21，实际为 %d 和 %d", repo.checkedUser, repo.checkedBook)
				}
			} else if repo.checkedUser != 0 || repo.checkedBook != 0 {
				t.Fatal("不应额外查询账本归属")
			}
		})
	}
}

func TestBookOwner(t *testing.T) {
	for _, id := range []uint{7, 9} {
		repo := &recordingBooks{}
		h := handler.NewBookHandler(service.NewBookService(repo))
		r := gin.New()
		r.Use(func(c *gin.Context) {
			// 模拟 Auth 成功后保存的身份。
			c.Set("user", &model.User{ID: id})
		})
		r.POST("/books", h.Create)
		r.GET("/books", h.List)

		body := `{"user_id":8,"name":" 旅行 "}`
		w := httptest.NewRecorder()
		r.ServeHTTP(w, httptest.NewRequest("POST", "/books", strings.NewReader(body)))
		t.Logf("登录用户=%d，JSON 指定=8，实际传给仓库的 UserID=%d", id, repo.created.UserID)
		if w.Code != 201 || repo.created.UserID != id || repo.created.Name != "旅行" {
			t.Fatalf("创建账本异常: status=%d book=%+v", w.Code, repo.created)
		}

		w = httptest.NewRecorder()
		r.ServeHTTP(w, httptest.NewRequest("GET", "/books?user_id=8", nil))
		if w.Code != 200 || repo.listedFor != id {
			t.Fatalf("登录用户=%d，实际查询用户=%d，status=%d", id, repo.listedFor, w.Code)
		}

		repo.createErr = gorm.ErrDuplicatedKey
		w = httptest.NewRecorder()
		r.ServeHTTP(w, httptest.NewRequest("POST", "/books", strings.NewReader(body)))
		if w.Code != 409 {
			t.Fatalf("重名应返回 409，实际 %d", w.Code)
		}
	}
}
