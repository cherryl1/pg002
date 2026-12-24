package router_test

import (
	"encoding/json"
	"fmt"
	"pg002/database"
	"pg002/model"
	"testing"
)

func TestCategoryIsolation(t *testing.T) {
	r, db := newTestRouter(t)
	a, cookie := registerAndLogin(t, r)
	b, _ := registerAndLogin(t, r)
	// 先有同名私人分类，再初始化两次，预设分类仍应恰好有一条。
	private := []model.Category{
		{UserID: &a, Name: "医疗健康", Type: 2},
		{UserID: &b, Name: "医疗健康", Type: 2},
	}
	if err := db.Create(&private).Error; err != nil {
		t.Fatal(err)
	}
	for range 2 {
		if err := database.SeedCategories(db); err != nil {
			t.Fatal(err)
		}
	}
	path := fmt.Sprintf("categories?user_id=%d", b)
	w := authRequest(t, r, "GET", path, cookie, 200)
	var categories []model.Category
	if err := json.Unmarshal(w.Body.Bytes(), &categories); err != nil {
		t.Fatal(err)
	}
	var preset, own int
	for i, c := range categories {
		if i > 0 && categories[i-1].ID >= c.ID {
			t.Fatal("分类应按 ID 升序排列")
		}
		if c.UserID != nil && *c.UserID != a {
			t.Fatalf("返回了其他用户的分类 %d", c.ID)
		}
		if c.UserID == nil && c.Name == "医疗健康" && c.Type == 2 {
			preset++
		}
		if c.ID == private[0].ID && c.UserID != nil {
			own++
		}
	}
	if preset != 1 || own != 1 {
		t.Fatalf("医疗健康应各有一条，实际预设 %d 条，个人 %d 条", preset, own)
	}
}
