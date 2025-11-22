package repositories

import (
	"SecureAdminPanelAPI/config"
	"SecureAdminPanelAPI/models"
)

//for creating user with the help of the models

func CreateUser(user *models.User) {
	config.DB.Create(user)
}

func FindUserByEmail(email string) (models.User, bool) {
	var user models.User
	result := config.DB.Where("email = ?", email).First(&user)
	return user, result.Error == nil
}

func FindUserByID(id uint) (models.User, bool) {
	var user models.User
	result := config.DB.First(&user, id)
	return user, result.Error == nil
}

func ListUsers() []models.User {
	var users []models.User
	config.DB.Find(&users)
	return users
}
func UpdateUser(user *models.User) {
	config.DB.Save(user)
}
func DeleteUser(id uint) {
	config.DB.Delete(&models.User{}, id)
}
