package model

// TrendPoint 表示一天或一个月的收支，日期为 YYYY-MM-DD 或 YYYY-MM，金额单位为分。
type TrendPoint struct {
	Date    string `json:"date"`
	Income  int64  `json:"income"`
	Expense int64  `json:"expense"`
}

type MonthlyStatistics struct {
	Income    int64 `json:"income"`
	Expense   int64 `json:"expense"`
	Balance   int64 `json:"balance"`
	BillCount int64 `json:"bill_count"`
}

// CategoryStatistics 表示一个支出分类在指定月份内的汇总，金额单位为分。
type CategoryStatistics struct {
	CategoryID uint   `json:"category_id"`
	Name       string `json:"name"`
	Total      int64  `json:"total"`
	BillCount  int64  `json:"bill_count"`
}
