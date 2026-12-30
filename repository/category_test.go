package repository_test

import (
	"strings"
	"testing"

	"pg002/repository"

	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

func TestCategoryNameQuery(t *testing.T) {
	db, err := gorm.Open(mysql.New(mysql.Config{SkipInitializeWithVersion: true}), &gorm.Config{
		DryRun: true, DisableAutomaticPing: true,
	})
	if err != nil {
		t.Fatal(err)
	}
	pool, err := db.DB()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { pool.Close() })
	var query string
	if err := db.Callback().Query().After("gorm:query").Register("test:category_name", func(tx *gorm.DB) {
		query = tx.Dialector.Explain(tx.Statement.SQL.String(), tx.Statement.Vars...)
	}); err != nil {
		t.Fatal(err)
	}
	repo := repository.NewCategoryRepo(db)
	for _, exclude := range []uint{0, 5} {
		query = ""
		if _, err := repo.NameExists(t.Context(), 7, "游戏", 2, exclude); err != nil {
			t.Fatal(err)
		}
		if !strings.Contains(query, "(user_id = 7 OR user_id IS NULL) AND name = '游戏' AND type = 2") ||
			!strings.Contains(query, "LIMIT 1") {
			t.Fatalf("分类重名查询范围异常: %s", query)
		}
		if exclude == 0 && strings.Contains(query, "id <>") || exclude == 5 && !strings.Contains(query, "id <> 5") {
			t.Fatalf("excludeID=%d，生成的查询为 %s", exclude, query)
		}
	}
}
