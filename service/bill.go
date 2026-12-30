package service

import (
	"context"
	"errors"
	"time"

	"pg002/model"

	"gorm.io/gorm"
)

type BillRepository interface {
	Create(ctx context.Context, bill *model.Bill) error
	ListByBookID(ctx context.Context, userID, bookID uint, q model.BillQuery) ([]model.Bill, int64, error)
	Update(ctx context.Context, userID uint, bill *model.Bill) (int64, error)
	BillExistsForUser(ctx context.Context, userID, billID uint) (bool, error)
	Delete(ctx context.Context, userID, billID uint) error
	MonthlyStatistics(
		ctx context.Context,
		userID, bookID uint,
		startDate, endDate string,
	) (model.MonthlyStatistics, error)
	CategoryStatistics(ctx context.Context, userID, bookID uint, startDate, endDate string) ([]model.CategoryStatistics, error)
	TrendStatistics(ctx context.Context, userID, bookID uint, startDate, endDate string, daily bool) ([]model.TrendPoint, error)
}

type BillCategoryRepository interface {
	FindForUser(ctx context.Context, userID, categoryID uint) (model.Category, error)
}

type BillBookRepository interface {
	ExistsForUser(ctx context.Context, userID, bookID uint) (bool, error)
}

type BillService struct {
	bills      BillRepository
	books      BillBookRepository
	categories BillCategoryRepository
}

func NewBillService(
	bills BillRepository,
	books BillBookRepository,
	categories BillCategoryRepository,
) *BillService {
	return &BillService{
		bills:      bills,
		books:      books,
		categories: categories,
	}
}

var (
	ErrInvalidAmount        = errors.New("金额必须大于0")
	ErrInvalidBillType      = errors.New("收支类型错误")
	ErrInvalidDate          = errors.New("日期格式错误")
	ErrInvalidTrendRange    = errors.New("趋势范围必须为 0、6 或 12")
	ErrCategoryNotFound     = errors.New("分类不存在")
	ErrCategoryTypeMismatch = errors.New("分类与收支类型不一致")
	ErrBillNotFound         = errors.New("账单不存在")
)

type BillInput struct {
	BookID     uint
	CategoryID uint
	Type       int
	Amount     int64
	Date       string
	Remark     string
}

// prepareBill 校验目标账本和分类，只构造允许用户填写的字段。
func (s *BillService) prepareBill(
	ctx context.Context,
	userID uint,
	input BillInput,
) (*model.Bill, error) {
	// 1. 校验金额
	if input.Amount <= 0 {
		return nil, ErrInvalidAmount
	}
	// 2. 校验收支类型
	if input.Type != 1 && input.Type != 2 {
		return nil, ErrInvalidBillType
	}
	// 3. 校验日期
	_, err := time.Parse("2006-01-02", input.Date)
	if err != nil {
		return nil, ErrInvalidDate
	}
	// 4. 校验账本归属
	bookExists, err := s.books.ExistsForUser(ctx, userID, input.BookID)
	if err != nil {
		return nil, err
	}
	if !bookExists {
		return nil, ErrBookNotFound
	}
	// 5. 查询分类并校验权限
	if input.CategoryID == 0 {
		return nil, ErrCategoryNotFound
	}
	category, err := s.categories.FindForUser(ctx, userID, input.CategoryID)
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, ErrCategoryNotFound
	}
	if err != nil {
		return nil, err
	}
	// 6. 校验分类和收支类型是否一致
	if category.Type != input.Type {
		return nil, ErrCategoryTypeMismatch
	}
	return &model.Bill{
		BookID:     input.BookID,
		CategoryID: input.CategoryID,
		Type:       input.Type,
		Amount:     input.Amount,
		Date:       input.Date,
		Remark:     input.Remark,
	}, nil
}

func (s *BillService) Create(ctx context.Context, userID uint, input BillInput) (*model.Bill, error) {
	bill, err := s.prepareBill(ctx, userID, input)
	if err != nil {
		return nil, err
	}
	if err := s.bills.Create(ctx, bill); err != nil {
		return nil, err
	}
	return bill, nil
}

func (s *BillService) Update(ctx context.Context, userID, billID uint, input BillInput) error {
	bill, err := s.prepareBill(ctx, userID, input)
	if err != nil {
		return err
	}
	bill.ID = billID
	rows, err := s.bills.Update(ctx, userID, bill)
	if err != nil {
		return err
	}
	if rows > 0 {
		return nil
	}
	// 同样的内容重复提交时 MySQL 可能返回 0，仅此时再查一次原账单归属。
	exists, err := s.bills.BillExistsForUser(ctx, userID, billID)
	if err != nil {
		return err
	}
	if !exists {
		return ErrBillNotFound
	}
	return nil
}

func (s *BillService) List(
	ctx context.Context,
	userID, bookID uint, q model.BillQuery,
) ([]model.Bill, int64, error) {
	bills, total, err := s.bills.ListByBookID(ctx, userID, bookID, q)
	if err != nil {
		return nil, 0, err
	}
	// 总数已经限定用户和账本，即使当前页为空也应保留总数。
	if total > 0 {
		return bills, total, nil
	}

	// 没有匹配行时，还需区分筛选结果为空和账本不可访问。
	bookExists, err := s.books.ExistsForUser(ctx, userID, bookID)
	if err != nil {
		return nil, 0, err
	}
	if !bookExists {
		return nil, 0, ErrBookNotFound
	}
	return []model.Bill{}, 0, nil
}

func (s *BillService) Delete(ctx context.Context, userID, billID uint) error {
	err := s.bills.Delete(ctx, userID, billID)
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return ErrBillNotFound
	}
	return err
}

// monthRange 返回当月首日和下月首日，查询时不包含下月首日。
func monthRange(monthStr string) (string, string, error) {
	month, err := time.Parse("2006-01", monthStr)
	if err != nil {
		return "", "", ErrInvalidDate
	}
	return month.Format(time.DateOnly), month.AddDate(0, 1, 0).Format(time.DateOnly), nil
}

// 统计查询已限定账本归属。仅当没有匹配账单时，才需区分空账本和无权访问。
func (s *BillService) checkEmptyBook(ctx context.Context, userID, bookID uint) error {
	exists, err := s.books.ExistsForUser(ctx, userID, bookID)
	if err != nil {
		return err
	}
	if !exists {
		return ErrBookNotFound
	}
	return nil
}

// TrendStatistics 以指定月份为最后一个月。months 为 0 时返回该月每日收支。
func (s *BillService) TrendStatistics(
	ctx context.Context, userID, bookID uint, monthStr string, months int,
) ([]model.TrendPoint, error) {
	month, err := time.Parse("2006-01", monthStr)
	if err != nil {
		return nil, ErrInvalidDate
	}
	end := month.AddDate(0, 1, 0)
	start := month
	layout := "2006-01"
	stepMonths, stepDays := 1, 0
	switch months {
	case 0:
		layout = time.DateOnly
		stepMonths, stepDays = 0, 1
	case 6, 12:
		start = end.AddDate(0, -months, 0)
	default:
		return nil, ErrInvalidTrendRange
	}
	if start.Year() < 1000 || end.Year() > 9999 {
		return nil, ErrInvalidDate
	}

	rows, err := s.bills.TrendStatistics(ctx, userID, bookID, start.Format(time.DateOnly), end.Format(time.DateOnly), months == 0)
	if err != nil {
		return nil, err
	}
	if len(rows) == 0 {
		if err := s.checkEmptyBook(ctx, userID, bookID); err != nil {
			return nil, err
		}
	}

	// 按日历顺序生成完整时间轴。没有分组的日期从 map 取到的收支均为零。
	byDate := make(map[string]model.TrendPoint, len(rows))
	for _, row := range rows {
		byDate[row.Date] = row
	}
	var points []model.TrendPoint
	for d := start; d.Before(end); d = d.AddDate(0, stepMonths, stepDays) {
		date := d.Format(layout)
		point := byDate[date]
		point.Date = date
		points = append(points, point)
	}
	return points, nil
}

func (s *BillService) MonthlyStatistics(
	ctx context.Context,
	userID, bookID uint,
	monthStr string,
) (model.MonthlyStatistics, error) {

	startDate, endDate, err := monthRange(monthStr)
	if err != nil {
		return model.MonthlyStatistics{}, err
	}

	stats, err := s.bills.MonthlyStatistics(
		ctx, userID, bookID, startDate, endDate,
	)
	if err != nil {
		return model.MonthlyStatistics{}, err
	}

	if stats.BillCount == 0 {
		if err := s.checkEmptyBook(ctx, userID, bookID); err != nil {
			return model.MonthlyStatistics{}, err
		}
	}

	stats.Balance = stats.Income - stats.Expense
	return stats, nil
}

func (s *BillService) CategoryStatistics(
	ctx context.Context, userID, bookID uint, monthStr string,
) ([]model.CategoryStatistics, error) {
	startDate, endDate, err := monthRange(monthStr)
	if err != nil {
		return nil, err
	}
	stats, err := s.bills.CategoryStatistics(ctx, userID, bookID, startDate, endDate)
	if err != nil {
		return nil, err
	}
	if len(stats) > 0 {
		return stats, nil
	}
	// 没有支出时，自己的账本返回空数组，其他账本返回 404。
	if err := s.checkEmptyBook(ctx, userID, bookID); err != nil {
		return nil, err
	}
	return []model.CategoryStatistics{}, nil
}
