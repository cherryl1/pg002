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

func TestCategoryWriteIsolation(t *testing.T) {
	r, db := newTestRouter(t)
	if err := database.SeedCategories(db); err != nil {
		t.Fatal(err)
	}
	a, alice := registerAndLogin(t, r)
	b, bob := registerAndLogin(t, r)
	var preset model.Category
	if err := db.Where("user_id IS NULL AND type = ? AND name = ?", 2, "餐饮美食").First(&preset).Error; err != nil {
		t.Fatal(err)
	}
	presetPath := fmt.Sprintf("categories/%d", preset.ID)
	const rename = `{"name":"休闲","type":1}`
	requestJSON(t, r, "PATCH", presetPath, alice, rename, 404)
	authRequest(t, r, "DELETE", presetPath, alice, 404)
	requestJSON(t, r, "POST", "categories", alice, `{"name":"餐饮美食","type":2}`, 409)

	body := fmt.Sprintf(`{"name":" 游戏 ","type":2,"user_id":%d}`, b)
	w := requestJSON(t, r, "POST", "categories", alice, body, 201)
	var cat model.Category
	if err := json.Unmarshal(w.Body.Bytes(), &cat); err != nil || cat.ID == 0 || cat.UserID == nil || *cat.UserID != a || cat.Name != "游戏" {
		t.Fatalf("创建分类异常: %s", w.Body.String())
	}
	requestJSON(t, r, "POST", "categories", alice, body, 409)
	requestJSON(t, r, "POST", "categories", bob, body, 201)
	requestJSON(t, r, "POST", "categories", alice, `{"name":"游戏","type":1}`, 201)
	requestJSON(t, r, "POST", "categories", alice, `{"name":"其他娱乐","type":2}`, 201)
	path := fmt.Sprintf("categories/%d", cat.ID)
	requestJSON(t, r, "PATCH", path, bob, rename, 404)
	requestJSON(t, r, "PATCH", path, alice, `{"name":"餐饮美食"}`, 409)
	requestJSON(t, r, "PATCH", path, alice, `{"name":"其他娱乐"}`, 409)
	for range 2 {
		requestJSON(t, r, "PATCH", path, alice, rename, 204)
	}
	var saved model.Category
	if err := db.First(&saved, cat.ID).Error; err != nil || saved.Name != "休闲" || saved.Type != 2 {
		t.Fatalf("重命名异常: %+v %v", saved, err)
	}

	var book model.Book
	if err := db.Where("user_id = ?", a).First(&book).Error; err != nil {
		t.Fatal(err)
	}
	bill := model.Bill{BookID: book.ID, CategoryID: cat.ID, Type: 2, Amount: 1250, Date: "2024-02-29"}
	if err := db.Create(&bill).Error; err != nil {
		t.Fatal(err)
	}
	// 不能向其他用户透露该分类是否已被使用。
	authRequest(t, r, "DELETE", path, bob, 404)
	authRequest(t, r, "DELETE", path, alice, 409)
	authRequest(t, r, "DELETE", fmt.Sprintf("bills/%d", bill.ID), alice, 204)
	authRequest(t, r, "DELETE", path, alice, 204)
	authRequest(t, r, "DELETE", path, alice, 404)
}
