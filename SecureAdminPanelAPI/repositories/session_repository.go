package repositories

import (
	"SecureAdminPanelAPI/config"
	"SecureAdminPanelAPI/models"
)

func SaveSession(s *models.Session) {
	config.DB.Create(s)
}

func FindSession(token string) (models.Session, bool) {
	var s models.Session
	result := config.DB.Where("refresh_token=?", token).First(&s)
	return s, result.Error == nil
}
func DeleteSession(token string) {
	config.DB.Where("refresh_token=?", token).Delete(&models.Session{})
}
