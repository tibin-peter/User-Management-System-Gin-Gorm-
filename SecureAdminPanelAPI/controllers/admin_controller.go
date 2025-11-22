package controllers

import (
	"SecureAdminPanelAPI/models"
	"SecureAdminPanelAPI/services"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"golang.org/x/crypto/bcrypt"
)

func AdminList(c *gin.Context) {
	c.JSON(http.StatusOK, services.ListUsers())
}

func AdminCreate(c *gin.Context) {
	var u models.User
	if c.ShouldBindJSON(&u) != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid"})
		return
	}
	h, _ := bcrypt.GenerateFromPassword([]byte(u.Password), bcrypt.DefaultCost)
	u.Password = string(h)
	if u.Role == "" {
		u.Role = "user"
	}
	services.CreateUser(u)
	c.JSON(http.StatusOK, gin.H{"message": "user created"})
}

func AdminUPdate(c *gin.Context) {
	id, _ := strconv.Atoi(c.Param("id"))
	u, ok := services.ListUsers()[id], true
	if !ok {
		c.JSON(http.StatusNotFound, gin.H{"error": "not found"})
		return
	}
	var req models.User
	if err := c.ShouldBindJSON(&u); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid"})
		return
	}
	if req.Email != "" {
		u.Email = req.Email
	}
	if req.Role != "" {
		u.Role = req.Role
	}
	if req.Password != "" {
		hash, _ := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
		u.Password = string(hash)
	}
	services.UpdateUser(&u)
	c.JSON(http.StatusOK, gin.H{"message": "updated"})
}
func AdminDelete(c *gin.Context) {
	id, _ := strconv.Atoi(c.Param("id"))
	services.DeleteUser(uint(id))
	c.JSON(http.StatusOK, gin.H{"message": "deleted"})
}
