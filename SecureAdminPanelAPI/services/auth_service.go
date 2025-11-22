package services

import (
	"SecureAdminPanelAPI/models"
	"SecureAdminPanelAPI/repositories"
	"SecureAdminPanelAPI/utils"
	"time"

	"golang.org/x/crypto/bcrypt"
)

func Signup(email, password string) bool {
	_, exists := repositories.FindUserByEmail(email)

	if exists {
		return false
	}

	hash, _ := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)

	user := models.User{
		Email:    email,
		Password: string(hash),
		Role:     "user",
	}
	repositories.CreateUser(&user)
	return true
}
func Login(email, password string) (string, string, bool) {
	user, ok := repositories.FindUserByEmail(email)
	if !ok {
		return "", "", false
	}

	if bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(password)) != nil {
		return "", "", false
	}
	access := utils.GenerateAccessToken(user)
	refresh, exp := utils.GenerateRefreshToken(&user)

	session := models.Session{
		UserID:       user.ID,
		RefreshToken: refresh,
		ExpiredAt:    exp,
	}
	repositories.SaveSession(&session)
	return access, refresh, true
}

func Refresh(refreshToken string) (string, bool) {
	session, ok := repositories.FindSession(refreshToken)
	if !ok || session.ExpiredAt < time.Now().Unix() {
		return "", false
	}
	user, ok := repositories.FindUserByID(session.ID)
	if !ok {
		return "", false
	}
	return utils.GenerateAccessToken(user), true
}

func Logout(refreshToken string) {
	repositories.DeleteSession(refreshToken)
}
