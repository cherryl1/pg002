package model

import "time"

type Session struct {
	TokenHash string `gorm:"primaryKey"`
	UserID    uint   `gorm:"index"`
	User      User
	ExpiresAt time.Time `gorm:"index"`
}
