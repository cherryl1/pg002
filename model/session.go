package model

import "time"

type Session struct {
	TokenHash string `gorm:"size:64;primaryKey"`
	UserID    uint   `gorm:"index"`
	User      User
	ExpiresAt time.Time `gorm:"index"`
}
