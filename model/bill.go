package model

type Bill struct {
	ID         uint     `json:"id"`
	BookID     uint     `json:"book_id" gorm:"index:book_date;index:book_amount"`
	Book       Book     `json:"-"`
	CategoryID uint     `json:"category_id" gorm:"index"`
	Category   Category `json:"-"`
	Type       int      `json:"type"`
	Amount     int64    `json:"amount" gorm:"index:book_amount;check:amount > 0"`
	Date       string   `json:"date" gorm:"type:date;index:book_date"`
	Remark     string   `json:"remark"`
}
