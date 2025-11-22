package services

import (
	"SecureAdminPanelAPI/models"
	"SecureAdminPanelAPI/repositories"
)

func ListUsers() []models.User {
	return repositories.ListUsers()
}

func CreateUser(u models.User) {
	repositories.CreateUser(&u)
}

func UpdateUser(u *models.User) {
	repositories.UpdateUser(u)
}

func DeleteUser(id uint) {
	repositories.DeleteUser(id)
}
