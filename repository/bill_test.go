package repository_test

import (
	"errors"
	"testing"

	"pg002/repository"

	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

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
