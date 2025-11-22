package controllers

import (
	"SecureAdminPanelAPI/services"
	"net/http"

	"github.com/gin-gonic/gin"
)

type AuthReq struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

func Singup(c *gin.Context) {
	var req AuthReq

	if c.ShouldBindJSON(&req) != nil || req.Email == "" || req.Password == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid"})
		return
	}
	if !services.Signup(req.Email, req.Password) {
		c.JSON(http.StatusBadRequest, gin.H{"error": "email exists"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "signup successful"})
}

func Login(c *gin.Context) {
	var req AuthReq

	if c.ShouldBindJSON(&req) != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid"})
		return
	}

	a, r, ok := services.Login(req.Email, req.Password)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "invalid credentials"})
		return
	}

	c.SetCookie("access_token", a, 300, "/", "", false, true)
	c.SetCookie("refresh_token", r, 86400, "/", "", false, true)

	c.JSON(http.StatusOK, gin.H{"message": "login successful"})
}

func Refresh(c *gin.Context) {
	r, _ := c.Cookie("refresh_token")

	newAccess, ok := services.Refresh(r)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "invalid refresh token"})
		return
	}

	c.SetCookie("access_token", newAccess, 3000, "/", "", false, true)
	c.JSON(http.StatusOK, gin.H{"message": "new access token issued"})
}

func Logout(c *gin.Context) {
	r, _ := c.Cookie("refresh_token")
	services.Logout(r)

	c.SetCookie("access_token", "", -1, "/", "", false, true)
	c.SetCookie("refresh_token", "", -1, "/", "", false, true)

	c.JSON(http.StatusOK, gin.H{"message": "logged out"})

}
