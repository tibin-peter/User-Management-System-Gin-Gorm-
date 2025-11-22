package models

type Session struct {
	ID           uint `gorm:"primaryKey"`
	UserID       uint
	RefreshToken string
	ExpiredAt    int64
}
