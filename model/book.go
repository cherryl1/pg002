package model

type Book struct {
	ID     uint   `json:"id" gorm:"primaryKey;autoIncrement"`
	UserID uint   `json:"-" gorm:"uniqueIndex:owner_book"`
	User   User   `json:"-"`
	Name   string `json:"name" gorm:"size:100;uniqueIndex:owner_book"`
	Remark string `json:"remark"`
}
