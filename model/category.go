package model

type Category struct {
	ID     uint   `json:"id"`
	UserID *uint  `json:"user_id" gorm:"uniqueIndex:owner_category"`
	User   User   `json:"-"`
	Name   string `json:"name" gorm:"uniqueIndex:owner_category"`
	Type   int    `json:"type" gorm:"uniqueIndex:owner_category;check:type IN (1,2)"`
}
