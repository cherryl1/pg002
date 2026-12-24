package repository

import (
	"context"
	"pg002/model"

	"gorm.io/gorm"
)

type BillRepo struct {
	db *gorm.DB
}

func NewBillRepo(db *gorm.DB) *BillRepo {
	return &BillRepo{db: db}
}

func (r *BillRepo) Create(
	ctx context.Context,
	bill *model.Bill,
) error {
	return gorm.G[model.Bill](r.db).Create(ctx, bill)
}

func (r *BillRepo) ListByBookID(
	ctx context.Context,
	userID, bookID uint,
) ([]model.Bill, error) {
	var bills []model.Bill

	// 将 DATE 作为文本读取，避免 parseTime=true 时返回带时区的时间戳。
	err := r.db.WithContext(ctx).
		Model(&model.Bill{}).
		Select("bills.id, bills.book_id, bills.category_id, bills.type, bills.amount, CAST(bills.date AS CHAR) AS date, bills.remark").
		Joins("INNER JOIN books ON bills.book_id = books.id").
		Where("books.user_id = ? AND books.id = ?", userID, bookID).
		Order("bills.date DESC, bills.id DESC").
		Find(&bills).Error

	return bills, err
}

// 修改、删除和归属检查使用相同条件，匹配账单当前所在的账本。
func (r *BillRepo) ownedBill(ctx context.Context, userID, billID uint) *gorm.DB {
	subQuery := r.db.WithContext(ctx).
		Model(&model.Book{}).
		Select("id").
		Where("user_id = ?", userID)

	return r.db.WithContext(ctx).
		Model(&model.Bill{}).
		Where("id = ? AND book_id IN (?)", billID, subQuery)
}

func (r *BillRepo) BillExistsForUser(ctx context.Context, userID, billID uint) (bool, error) {
	var count int64
	err := r.ownedBill(ctx, userID, billID).Count(&count).Error
	return count > 0, err
}

func (r *BillRepo) Update(
	ctx context.Context,
	userID uint,
	bill *model.Bill,
) (int64, error) {
	result := r.ownedBill(ctx, userID, bill.ID).Updates(map[string]any{
		"book_id":     bill.BookID,
		"category_id": bill.CategoryID,
		"amount":      bill.Amount,
		"type":        bill.Type,
		"date":        bill.Date,
		"remark":      bill.Remark,
	})

	return result.RowsAffected, result.Error
}

func (r *BillRepo) Delete(ctx context.Context, userID, billID uint) error {
	result := r.ownedBill(ctx, userID, billID).Delete(&model.Bill{})
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return gorm.ErrRecordNotFound
	}
	return nil
}
