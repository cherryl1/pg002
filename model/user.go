package model

type User struct {
	ID           uint   `json:"id"`
	Email        string `gorm:"size:191;not null;uniqueIndex" json:"email"`
	PasswordHash string `gorm:"size:255;not null" json:"-"`
	Nickname     string `gorm:"size:50;not null" json:"nickname"`
	Admin        bool   `json:"admin"`
	Disabled     bool   `json:"disabled"`
}
