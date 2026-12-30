package repository_test

import (
	"errors"
	"strings"
	"testing"

	"pg002/model"
	"pg002/repository"

	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

func TestBillPageQueries(t *testing.T) {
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
	var queries []string
	// 模拟 COUNT 的单行结果，同时记录实际生成的 MySQL 查询。
	err = db.Callback().Query().After("gorm:query").Register("test:bill_page", func(tx *gorm.DB) {
		queries = append(queries, tx.Dialector.Explain(tx.Statement.SQL.String(), tx.Statement.Vars...))
		if count, ok := tx.Statement.Dest.(*int64); ok {
			*count = 35
			tx.RowsAffected = 1
		}
	})
	if err != nil {
		t.Fatal(err)
	}
	repo := repository.NewBillRepo(db)
	minimum, maximum := int64(0), int64(5000)
	q := model.BillQuery{
		Page: 4, PageSize: 10, Type: 2, CategoryID: 3,
		StartDate: "2026-12-01", EndDate: "2026-12-31",
		MinAmount: &minimum, MaxAmount: &maximum, Keyword: " 午饭50%_! ",
	}
	_, total, err := repo.ListByBookID(t.Context(), 7, 21, q)
	if err != nil || total != 35 || len(queries) != 2 {
		t.Fatalf("第 4 页应执行两条查询，实际 total=%d err=%v sql=%v", total, err, queries)
	}
	for _, sql := range queries {
		if !strings.Contains(sql, "books.user_id = 7 AND books.id = 21") {
			t.Fatalf("未限定用户和账本: %s", sql)
		}
		for _, condition := range []string{
			"bills.type = 2", "bills.category_id = 3", "bills.date >= '2026-12-01'", "bills.date <= '2026-12-31'",
			"bills.amount >= 0", "bills.amount <= 5000",
			"INNER JOIN categories ON bills.category_id = categories.id",
			"(bills.remark LIKE '%午饭50!%!_!!%' ESCAPE '!' OR categories.name LIKE '%午饭50!%!_!!%' ESCAPE '!')",
		} {
			if !strings.Contains(sql, condition) {
				t.Fatalf("缺少筛选条件 %s: %s", condition, sql)
			}
		}
	}
	if !strings.Contains(strings.ToLower(queries[0]), "count(*)") || strings.Contains(queries[0], "LIMIT") ||
		!strings.Contains(queries[1], "ORDER BY bills.date DESC, bills.id DESC LIMIT 10 OFFSET 30") {
		t.Fatalf("分页 SQL 异常: %v", queries)
	}
	queries = nil
	items, total, err := repo.ListByBookID(t.Context(), 7, 21, model.BillQuery{Page: 5, PageSize: 10})
	if err != nil || total != 35 || items == nil || len(items) != 0 || len(queries) != 1 {
		t.Fatalf("第 5 页只应统计总数，实际 total=%d err=%v sql=%v", total, err, queries)
	}
	if strings.Contains(queries[0], "bills.amount") || strings.Contains(queries[0], "bills.type") {
		t.Fatalf("未传筛选参数时意外限定了金额或收支: %s", queries[0])
	}
	queries = nil
	_, _, err = repo.ListByBookID(t.Context(), 7, 21, model.BillQuery{Page: 1, PageSize: 10, Keyword: "  \t "})
	if err != nil || len(queries) != 2 {
		t.Fatalf("空白关键词查询异常: %v %v", err, queries)
	}
	for _, sql := range queries {
		if strings.Contains(sql, "JOIN categories") || strings.Contains(sql, "LIKE") {
			t.Fatalf("空白关键词不应关联分类或筛选备注: %s", sql)
		}
	}
	for _, tc := range []struct{ sort, order, want string }{
		{"date", "asc", "bills.date ASC, bills.id ASC"},
		{"date", "desc", "bills.date DESC, bills.id DESC"},
		{"amount", "asc", "bills.amount ASC, bills.id ASC"},
		{"amount", "desc", "bills.amount DESC, bills.id DESC"},
		{"unknown", "unknown", "bills.date DESC, bills.id DESC"},
	} {
		queries = nil
		q.Sort, q.Order = tc.sort, tc.order
		_, _, err := repo.ListByBookID(t.Context(), 7, 21, q)
		if err != nil || len(queries) != 2 || strings.Contains(queries[0], "ORDER BY") ||
			!strings.Contains(queries[1], "ORDER BY "+tc.want+" LIMIT 10 OFFSET 30") {
			t.Fatalf("排序 %s %s 异常: %v %v", tc.sort, tc.order, err, queries)
		}
	}
}

func TestDeleteBillPreservesDatabaseError(t *testing.T) {
	// 不连接 MySQL，在删除前模拟数据库错误，此时 RowsAffected 也是 0。
	db, err := gorm.Open(mysql.New(mysql.Config{SkipInitializeWithVersion: true}), &gorm.Config{
		DryRun: true, DisableAutomaticPing: true, SkipDefaultTransaction: true,
	})
	if err != nil {
		t.Fatal(err)
	}
	pool, err := db.DB()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { pool.Close() })
	dbErr := errors.New("模拟数据库连接中断")
	if err := db.Callback().Delete().Before("gorm:delete").Register("test:delete_error", func(tx *gorm.DB) {
		tx.AddError(dbErr)
	}); err != nil {
		t.Fatal(err)
	}
	if err := repository.NewBillRepo(db).Delete(t.Context(), 7, 42); !errors.Is(err, dbErr) {
		t.Fatalf("预期保留数据库错误，实际为 %v", err)
	}
}
