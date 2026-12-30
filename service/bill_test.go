package service_test

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"testing"

	"pg002/model"
	"pg002/service"

	"gorm.io/gorm"
)

// 用户 7 有账本 21，可使用支出分类 1 和收入分类 2。
type billStore struct {
	trend                           []model.TrendPoint
	daily                           bool
	groups                          []model.CategoryStatistics
	stats                           model.MonthlyStatistics
	statsErr                        error
	statsCalls                      int
	start, end                      string
	bookErr, categoryErr, createErr error
	writes                          int
	listedBills                     []model.Bill
	listErr                         error
	listCalls                       int
	bookChecks                      int
	updateRows                      int64
	updateErr, checkErr             error
	updated                         *model.Bill
	updateUser, checkUser, checkID  uint
	billExists                      bool
	deleteErr                       error
	deleteUser, deleteID            uint
}

func (s *billStore) MonthlyStatistics(_ context.Context, userID, bookID uint, start, end string) (model.MonthlyStatistics, error) {
	s.statsCalls++
	s.start, s.end = start, end
	if userID != 7 || bookID != 21 {
		return model.MonthlyStatistics{}, nil
	}
	return s.stats, s.statsErr
}

func (s *billStore) CategoryStatistics(_ context.Context, userID, bookID uint, start, end string) ([]model.CategoryStatistics, error) {
	s.statsCalls++
	s.start, s.end = start, end
	if userID != 7 || bookID != 21 {
		return nil, nil
	}
	return s.groups, s.statsErr
}

func (s *billStore) TrendStatistics(_ context.Context, userID, bookID uint, start, end string, daily bool) ([]model.TrendPoint, error) {
	s.statsCalls++
	s.start, s.end, s.daily = start, end, daily
	if userID != 7 || bookID != 21 {
		return nil, nil
	}
	return s.trend, s.statsErr
}

func TestTrendStatisticsMonthly(t *testing.T) {
	s := &billStore{trend: []model.TrendPoint{
		{Date: "2024-02", Expense: 20},
		{Date: "2023-09", Income: 500},
		{Date: "2023-12", Income: 100, Expense: 75},
	}}
	got, err := service.NewBillService(s, s, nil).TrendStatistics(t.Context(), 7, 21, "2024-02", 6)
	want := []model.TrendPoint{
		{Date: "2023-09", Income: 500}, {Date: "2023-10"}, {Date: "2023-11"},
		{Date: "2023-12", Income: 100, Expense: 75}, {Date: "2024-01"}, {Date: "2024-02", Expense: 20},
	}
	if err != nil || !slices.Equal(got, want) {
		t.Fatalf("跨年趋势 = %+v, err = %v", got, err)
	}
	if s.statsCalls != 1 || s.bookChecks != 0 || s.daily || s.start != "2023-09-01" || s.end != "2024-03-01" {
		t.Fatalf("月趋势查询参数或调用次数错误: %+v", s)
	}
}

func TestTrendStatisticsDaily(t *testing.T) {
	for _, tc := range []struct {
		month, end string
		days       int
	}{
		{"2024-02", "2024-03-01", 29},
		{"2025-02", "2025-03-01", 28},
		{"2026-04", "2026-05-01", 30},
		{"2026-12", "2027-01-01", 31},
	} {
		t.Run(tc.month, func(t *testing.T) {
			last := model.TrendPoint{Date: fmt.Sprintf("%s-%d", tc.month, tc.days), Income: 250, Expense: 50}
			s := &billStore{trend: []model.TrendPoint{last}}
			got, err := service.NewBillService(s, s, nil).TrendStatistics(t.Context(), 7, 21, tc.month, 0)
			if err != nil || len(got) != tc.days || !s.daily || s.start != tc.month+"-01" || s.end != tc.end {
				t.Fatalf("日趋势共 %d 天，查询参数 %+v, err = %v", len(got), s, err)
			}
			for i, point := range got {
				want := model.TrendPoint{Date: fmt.Sprintf("%s-%02d", tc.month, i+1)}
				if i == tc.days-1 {
					want = last
				}
				if point != want {
					t.Fatalf("第 %d 天期望 %+v，得到 %+v", i+1, want, point)
				}
			}
		})
	}
}

func TestTrendStatisticsEmptyYear(t *testing.T) {
	s := &billStore{}
	got, err := service.NewBillService(s, s, nil).TrendStatistics(t.Context(), 7, 21, "2026-12", 12)
	if err != nil || len(got) != 12 || s.daily || s.start != "2026-01-01" || s.end != "2027-01-01" ||
		s.statsCalls != 1 || s.bookChecks != 1 {
		t.Fatalf("空账本趋势异常: %+v, store = %+v, err = %v", got, s, err)
	}
	for i, point := range got {
		if point != (model.TrendPoint{Date: fmt.Sprintf("2026-%02d", i+1)}) {
			t.Fatalf("第 %d 月应补零，得到 %+v", i+1, point)
		}
	}
}

func TestTrendStatisticsErrors(t *testing.T) {
	dbErr := errors.New("数据库异常")
	for _, tc := range []struct {
		name          string
		month         string
		months        int
		bookID        uint
		store         billStore
		wantErr       error
		calls, checks int
	}{
		{"无效月份", "2026-13", 6, 21, billStore{}, service.ErrInvalidDate, 0, 0},
		{"起点越界", "1000-01", 12, 21, billStore{}, service.ErrInvalidDate, 0, 0},
		{"终点越界", "9999-12", 0, 21, billStore{}, service.ErrInvalidDate, 0, 0},
		{"无效范围", "2026-12", 3, 21, billStore{}, service.ErrInvalidTrendRange, 0, 0},
		{"无权访问", "2026-12", 6, 22, billStore{}, service.ErrBookNotFound, 1, 1},
		{"统计失败", "2026-12", 0, 21, billStore{statsErr: dbErr}, dbErr, 1, 0},
		{"归属查询失败", "2026-12", 12, 21, billStore{bookErr: dbErr}, dbErr, 1, 1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s := &tc.store
			got, err := service.NewBillService(s, s, nil).TrendStatistics(t.Context(), 7, tc.bookID, tc.month, tc.months)
			if got != nil || !errors.Is(err, tc.wantErr) || s.statsCalls != tc.calls || s.bookChecks != tc.checks {
				t.Fatalf("结果 %+v, err = %v, 统计 %d 次，归属检查 %d 次", got, err, s.statsCalls, s.bookChecks)
			}
		})
	}
}

func TestCategoryStatistics(t *testing.T) {
	dbErr := errors.New("数据库异常")
	rows := []model.CategoryStatistics{{CategoryID: 3, Total: 5000}, {CategoryID: 8, Total: 2000}}
	for _, tc := range []struct {
		name    string
		bookID  uint
		store   billStore
		wantErr error
		checks  int
	}{
		{"有支出", 21, billStore{groups: rows}, nil, 0},
		{"无支出", 21, billStore{}, nil, 1},
		{"无权访问", 22, billStore{}, service.ErrBookNotFound, 1},
		{"统计失败", 21, billStore{statsErr: dbErr}, dbErr, 0},
		{"归属查询失败", 21, billStore{bookErr: dbErr}, dbErr, 1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s := &tc.store
			got, err := service.NewBillService(s, s, nil).CategoryStatistics(t.Context(), 7, tc.bookID, "2026-12")
			if !errors.Is(err, tc.wantErr) || s.statsCalls != 1 || s.bookChecks != tc.checks ||
				s.start != "2026-12-01" || s.end != "2027-01-01" {
				t.Fatalf("统计参数或调用次数错误: %+v err=%v", s, err)
			}
			if err == nil && (got == nil || len(got) != len(s.groups)) {
				t.Fatalf("分类统计结果异常: %#v", got)
			}
		})
	}
}

func TestMonthlyStatistics(t *testing.T) {
	dbErr := errors.New("数据库异常")
	for _, tc := range []struct {
		name    string
		bookID  uint
		store   billStore
		wantErr error
		checks  int
	}{
		{"有账单无需额外检查", 21, billStore{stats: model.MonthlyStatistics{Income: 100, Expense: 250, BillCount: 2}}, nil, 0},
		{"空月份", 21, billStore{}, nil, 1},
		{"不可访问的账本", 22, billStore{}, service.ErrBookNotFound, 1},
		{"统计失败", 21, billStore{statsErr: dbErr}, dbErr, 0},
		{"归属查询失败", 21, billStore{bookErr: dbErr}, dbErr, 1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s := &tc.store
			got, err := service.NewBillService(s, s, nil).MonthlyStatistics(t.Context(), 7, tc.bookID, "2026-12")
			if !errors.Is(err, tc.wantErr) || s.statsCalls != 1 || s.bookChecks != tc.checks {
				t.Fatalf("统计 %d 次，归属检查 %d 次，错误 %v", s.statsCalls, s.bookChecks, err)
			}
			if s.start != "2026-12-01" || s.end != "2027-01-01" {
				t.Fatalf("月份边界错误: %s ~ %s", s.start, s.end)
			}
			if got.Balance != s.stats.Income-s.stats.Expense {
				t.Fatalf("结余错误: %+v", got)
			}
		})
	}
}

func (s *billStore) Delete(_ context.Context, userID, billID uint) error {
	s.deleteUser, s.deleteID = userID, billID
	return s.deleteErr
}

func TestDeleteBill(t *testing.T) {
	dbErr := errors.New("数据库连接中断")
	for _, tc := range []struct {
		name          string
		repoErr, want error
	}{
		{"删除成功", nil, nil},
		{"账单不存在或无权访问", fmt.Errorf("删除失败: %w", gorm.ErrRecordNotFound), service.ErrBillNotFound},
		{"数据库异常", dbErr, dbErr},
	} {
		t.Run(tc.name, func(t *testing.T) {
			store := &billStore{deleteErr: tc.repoErr}
			err := service.NewBillService(store, nil, nil).Delete(t.Context(), 7, 42)
			if !errors.Is(err, tc.want) {
				t.Fatalf("期望 %v，实际 %v", tc.want, err)
			}
			if store.deleteUser != 7 || store.deleteID != 42 || store.checkID != 0 {
				t.Fatalf("删除参数错误或发生了多余的归属查询: %+v", store)
			}
		})
	}
}

func (s *billStore) Update(_ context.Context, userID uint, bill *model.Bill) (int64, error) {
	s.updateUser, s.updated = userID, bill
	return s.updateRows, s.updateErr
}

func (s *billStore) BillExistsForUser(_ context.Context, userID, billID uint) (bool, error) {
	s.checkUser, s.checkID = userID, billID
	return s.billExists, s.checkErr
}

func (s *billStore) ListByBookID(_ context.Context, userID, bookID uint, q model.BillQuery) ([]model.Bill, int64, error) {
	s.listCalls++
	if s.listErr != nil {
		return nil, 0, s.listErr
	}
	if userID != 7 || bookID != 21 {
		return []model.Bill{}, 0, nil
	}
	total := int64(len(s.listedBills))
	if int64((q.Page-1)*q.PageSize) >= total {
		return []model.Bill{}, total, nil
	}
	return s.listedBills, total, nil
}

func (s *billStore) ExistsForUser(_ context.Context, userID, bookID uint) (bool, error) {
	s.bookChecks++
	if s.bookErr != nil {
		return false, s.bookErr
	}
	return userID == 7 && bookID == 21, nil
}

func (s *billStore) FindForUser(_ context.Context, userID, categoryID uint) (model.Category, error) {
	if s.categoryErr != nil {
		return model.Category{}, s.categoryErr
	}
	if userID != 7 || (categoryID != 1 && categoryID != 2) {
		return model.Category{}, fmt.Errorf("查询分类: %w", gorm.ErrRecordNotFound)
	}
	if categoryID == 1 {
		return model.Category{ID: 1, Type: 2}, nil
	}
	return model.Category{ID: 2, Type: 1}, nil
}

func (s *billStore) Create(_ context.Context, bill *model.Bill) error {
	s.writes++
	if s.createErr != nil {
		return s.createErr
	}
	bill.ID = 42
	return nil
}

func TestListBills(t *testing.T) {
	dbErr := errors.New("数据库连接失败")
	rows := []model.Bill{{ID: 42, BookID: 21}, {ID: 41, BookID: 21}}
	for _, tc := range []struct {
		name           string
		userID, bookID uint
		store          billStore
		wantErr        error
		wantChecks     int
	}{
		{"有账单直接返回", 7, 21, billStore{listedBills: rows}, nil, 0},
		{"自己的空账本", 7, 21, billStore{}, nil, 1},
		{"其他用户的账本", 8, 21, billStore{listedBills: rows}, service.ErrBookNotFound, 1},
		{"不存在的账本", 7, 99, billStore{}, service.ErrBookNotFound, 1},
		{"编号为零不能跳过归属校验", 7, 0, billStore{}, service.ErrBookNotFound, 1},
		{"查询账单失败", 7, 21, billStore{listErr: dbErr}, dbErr, 0},
		{"检查归属失败", 7, 21, billStore{bookErr: dbErr}, dbErr, 1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			store := &tc.store
			got, total, err := service.NewBillService(store, store, nil).List(t.Context(), tc.userID, tc.bookID, model.BillQuery{Page: 1, PageSize: 10})
			if !errors.Is(err, tc.wantErr) {
				t.Fatalf("实际错误 %v，预期 %v", err, tc.wantErr)
			}
			if store.listCalls != 1 || store.bookChecks != tc.wantChecks {
				t.Fatalf("查询账单 %d 次，检查归属 %d 次，预期 1 和 %d", store.listCalls, store.bookChecks, tc.wantChecks)
			}
			if err != nil {
				if got != nil {
					t.Fatal("查询失败不应返回账单")
				}
				return
			}
			if got == nil || len(got) != len(store.listedBills) || total != int64(len(store.listedBills)) {
				t.Fatalf("应返回非 nil 的切片，长度为 %d，实际为 %#v", len(store.listedBills), got)
			}
			for i, bill := range got {
				if bill.ID != store.listedBills[i].ID {
					t.Fatal("账单顺序错误")
				}
			}
		})
	}
}

func TestListBillsPastLastPage(t *testing.T) {
	store := &billStore{listedBills: make([]model.Bill, 35)}
	items, total, err := service.NewBillService(store, store, nil).List(t.Context(), 7, 21, model.BillQuery{Page: 5, PageSize: 10})
	if err != nil || items == nil || len(items) != 0 || total != 35 || store.bookChecks != 0 {
		t.Fatalf("超出末页应保留总数且不再查账本，实际 items=%#v total=%d checks=%d err=%v", items, total, store.bookChecks, err)
	}
}

func TestCreateBill(t *testing.T) {
	dbErr := errors.New("数据库连接失败")
	for _, tc := range []struct {
		name           string
		amount         int64
		kind           int
		date           string
		book, category uint
		store          billStore
		want           error
	}{
		{"支出", 2500, 2, "2026-12-24", 21, 1, billStore{}, nil},
		{"收入及闰日", 1, 1, "2024-02-29", 21, 2, billStore{}, nil},
		{"零金额", 0, 2, "2026-12-24", 21, 1, billStore{}, service.ErrInvalidAmount},
		{"负金额", -1, 2, "2026-12-24", 21, 1, billStore{}, service.ErrInvalidAmount},
		{"非法类型", 1, 3, "2026-12-24", 21, 1, billStore{}, service.ErrInvalidBillType},
		{"无效日期", 1, 2, "2026-02-29", 21, 1, billStore{}, service.ErrInvalidDate},
		{"账本不可用", 1, 2, "2026-12-24", 22, 1, billStore{}, service.ErrBookNotFound},
		{"分类不可用", 1, 2, "2026-12-24", 21, 3, billStore{}, service.ErrCategoryNotFound},
		{"分类编号为零", 1, 2, "2026-12-24", 21, 0, billStore{}, service.ErrCategoryNotFound},
		{"工资记为支出", 1, 2, "2026-12-24", 21, 2, billStore{}, service.ErrCategoryTypeMismatch},
		{"查账本失败", 1, 2, "2026-12-24", 21, 1, billStore{bookErr: dbErr}, dbErr},
		{"查分类失败", 1, 2, "2026-12-24", 21, 1, billStore{categoryErr: dbErr}, dbErr},
		{"写入失败", 1, 2, "2026-12-24", 21, 1, billStore{createErr: dbErr}, dbErr},
	} {
		t.Run(tc.name, func(t *testing.T) {
			store := &tc.store
			s := service.NewBillService(store, store, store)
			input := service.BillInput{
				BookID: tc.book, CategoryID: tc.category, Amount: tc.amount,
				Type: tc.kind, Date: tc.date, Remark: "测试",
			}
			bill, err := s.Create(t.Context(), 7, input)
			if !errors.Is(err, tc.want) {
				t.Fatalf("实际错误 %v，未匹配预期错误 %v", err, tc.want)
			}
			if err != nil {
				if bill != nil || (store.createErr == nil && store.writes != 0) {
					t.Fatal("校验失败不应写入，失败时不应返回账单")
				}
				return
			}
			if store.writes != 1 || bill == nil || bill.ID != 42 || bill.BookID != tc.book ||
				bill.CategoryID != tc.category || bill.Amount != tc.amount || bill.Type != tc.kind ||
				bill.Date != tc.date || bill.Remark != input.Remark {
				t.Fatalf("写入次数或账单内容异常: %d %+v", store.writes, bill)
			}
		})
	}
}

func TestUpdateBill(t *testing.T) {
	dbErr := errors.New("数据库连接失败")
	for _, tc := range []struct {
		name               string
		bookID, categoryID uint
		store              billStore
		want               error
		update, recheck    bool
	}{
		{"正常更新", 21, 1, billStore{updateRows: 1}, nil, true, false},
		{"重复提交", 21, 1, billStore{billExists: true}, nil, true, true},
		{"账单不存在或不属于当前用户", 21, 1, billStore{}, service.ErrBillNotFound, true, true},
		{"目标账本无权访问", 22, 1, billStore{}, service.ErrBookNotFound, false, false},
		{"分类无权访问", 21, 3, billStore{}, service.ErrCategoryNotFound, false, false},
		{"收支不一致", 21, 2, billStore{}, service.ErrCategoryTypeMismatch, false, false},
		{"更新失败", 21, 1, billStore{updateErr: dbErr}, dbErr, true, false},
		{"复查失败", 21, 1, billStore{checkErr: dbErr}, dbErr, true, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			store := &tc.store
			s := service.NewBillService(store, store, store)
			input := service.BillInput{BookID: tc.bookID, CategoryID: tc.categoryID, Type: 2, Amount: 3200, Date: "2026-12-24"}
			err := s.Update(t.Context(), 7, 42, input)
			if !errors.Is(err, tc.want) || store.writes != 0 {
				t.Fatalf("更新错误 %v，预期 %v，额外插入次数 %d", err, tc.want, store.writes)
			}
			if (store.updated != nil) != tc.update || (store.checkID != 0) != tc.recheck {
				t.Fatalf("更新或复查次数异常: %+v", store)
			}
			if tc.update && (store.updateUser != 7 || store.updated.ID != 42 || store.updated.BookID != 21 ||
				store.updated.CategoryID != 1 || store.updated.Amount != 3200 || store.updated.Type != 2 ||
				store.updated.Date != input.Date || store.updated.Remark != "") {
				t.Fatalf("更新参数错误: %+v", store.updated)
			}
			if tc.recheck && (store.checkUser != 7 || store.checkID != 42) {
				t.Fatalf("复查对象错误: user=%d bill=%d", store.checkUser, store.checkID)
			}
		})
	}
}
