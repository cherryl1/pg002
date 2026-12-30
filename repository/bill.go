package repository

import (
	"context"
	"strings"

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

// 只使用预设的 SQL 片段。主排序值相同时按唯一 ID 排序，保证翻页顺序确定。
func billOrder(q model.BillQuery) string {
	column := "bills.date"
	if q.Sort == "amount" {
		column = "bills.amount"
	}
	if q.Order == "asc" {
		return column + " ASC, bills.id ASC"
	}
	return column + " DESC, bills.id DESC"
}

func (r *BillRepo) ListByBookID(
	ctx context.Context,
	userID, bookID uint,
	q model.BillQuery,
) ([]model.Bill, int64, error) {
	var bills []model.Bill
	var total int64

	offset := (q.Page - 1) * q.PageSize
	query := r.db.WithContext(ctx).
		Model(&model.Bill{}).
		Joins("INNER JOIN books ON bills.book_id = books.id").
		Where("books.user_id = ? AND books.id = ?", userID, bookID)

	// 先拼好全部筛选条件，确保总数和当页数据使用相同的查询范围。
	if q.Type != 0 {
		query = query.Where("bills.type = ?", q.Type)
	}
	if q.CategoryID != 0 {
		query = query.Where("bills.category_id = ?", q.CategoryID)
	}
	if q.StartDate != "" {
		query = query.Where("bills.date >= ?", q.StartDate)
	}
	if q.EndDate != "" {
		query = query.Where("bills.date <= ?", q.EndDate)
	}
	if q.MinAmount != nil {
		query = query.Where("bills.amount >= ?", *q.MinAmount)
	}
	if q.MaxAmount != nil {
		query = query.Where("bills.amount <= ?", *q.MaxAmount)
	}
	if keyword := strings.TrimSpace(q.Keyword); keyword != "" {
		keyword = strings.NewReplacer(
			"!", "!!", "%", "!%", "_", "!_",
		).Replace(keyword)

		pattern := "%" + keyword + "%"

		query = query.
			Joins("INNER JOIN categories ON bills.category_id = categories.id").
			Where(
				"(bills.remark LIKE ? ESCAPE '!' OR categories.name LIKE ? ESCAPE '!')",
				pattern, pattern,
			)
	}

	query = query.Session(&gorm.Session{})
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	if int64(offset) >= total {
		return []model.Bill{}, total, nil
	}
	err := query.
		Select("bills.id, bills.book_id, bills.category_id, bills.type, bills.amount, CAST(bills.date AS CHAR) AS date, bills.remark").
		Order(billOrder(q)).
		Limit(q.PageSize).
		Offset(offset).
		Find(&bills).Error
	return bills, total, err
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

// 三种统计都限定当前用户的账本，日期范围包含起点、不包含终点。
func (r *BillRepo) statisticsQuery(ctx context.Context, userID, bookID uint, startDate, endDate string) *gorm.DB {
	return r.db.WithContext(ctx).
		Model(&model.Bill{}).
		Joins("INNER JOIN books ON bills.book_id = books.id").
		Where("books.user_id = ? AND books.id = ?", userID, bookID).
		Where("bills.date >= ? AND bills.date < ?", startDate, endDate)
}

const incomeExpenseSQL = `
	COALESCE(SUM(CASE WHEN bills.type = 1 THEN bills.amount ELSE 0 END), 0) AS income,
	COALESCE(SUM(CASE WHEN bills.type = 2 THEN bills.amount ELSE 0 END), 0) AS expense`

func (r *BillRepo) TrendStatistics(
	ctx context.Context, userID, bookID uint, startDate, endDate string, daily bool,
) ([]model.TrendPoint, error) {
	period := "DATE_FORMAT(bills.date, '%Y-%m')"
	if daily {
		period = "DATE_FORMAT(bills.date, '%Y-%m-%d')"
	}
	var points []model.TrendPoint
	err := r.statisticsQuery(ctx, userID, bookID, startDate, endDate).
		Select(period + " AS date, " + incomeExpenseSQL).
		Group(period).
		Scan(&points).Error
	return points, err
}

func (r *BillRepo) MonthlyStatistics(
	ctx context.Context,
	userID, bookID uint,
	startDate, endDate string,
) (model.MonthlyStatistics, error) {

	var stats model.MonthlyStatistics

	err := r.statisticsQuery(ctx, userID, bookID, startDate, endDate).
		Select("COUNT(*) AS bill_count, " + incomeExpenseSQL).
		Scan(&stats).Error

	return stats, err
}

func (r *BillRepo) CategoryStatistics(
	ctx context.Context,
	userID, bookID uint,
	startDate, endDate string,
) ([]model.CategoryStatistics, error) {

	var stats []model.CategoryStatistics

	err := r.statisticsQuery(ctx, userID, bookID, startDate, endDate).
		Select(`
			bills.category_id,
			categories.name,
			SUM(bills.amount) AS total,
			COUNT(*) AS bill_count
		`).
		Joins("INNER JOIN categories ON bills.category_id = categories.id").
		Where("bills.type = ?", 2).
		Group("bills.category_id, categories.name").
		Order("total DESC, bills.category_id ASC").
		Scan(&stats).Error

	return stats, err
}
