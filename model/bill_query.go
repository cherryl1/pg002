package model

type BillQuery struct {
	Page       int
	PageSize   int
	Type       int
	CategoryID uint
	StartDate  string
	EndDate    string
	MinAmount  *int64
	MaxAmount  *int64
	Keyword    string
	Sort       string
	Order      string
}
