package models

import "gorm.io/gorm"

type User struct {
	gorm.Model
	Name     string  `json:"name" binding:"required"`
	Email    string  `json:"emil" binding:"required,emil" gorm:"unique" `
	Password string  `json:"password" binding:"required"`
	Profile  Profile `json:"profile" gorm:"foreignKey:UserID"`
}
