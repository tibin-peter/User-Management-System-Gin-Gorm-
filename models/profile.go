package models

import "gorm.io/gorm"

type Profile struct {
	gorm.Model
	UserID   uint   `json:"user_id"`
	Age      int    `json:"age"`
	Location string `json:"location"`
	Bio      string `json:"bio"`
}
