package model

type User struct {
	ID           uint   `json:"id"`
	Email        string `gorm:"uniqueIndex" json:"email"`
	PasswordHash string `json:"-"`
	Nickname     string `json:"nickname"`
	Admin        bool   `json:"admin"`
	Disabled     bool   `json:"disabled"`
}
