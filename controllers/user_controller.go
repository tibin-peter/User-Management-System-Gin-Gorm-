package controllers

import (
	"UserManagement/config"
	"UserManagement/models"
	"net/http"

	"github.com/gin-gonic/gin"
)

// function for get all users
func GetUsers(c *gin.Context) {
	var users []models.User
	config.DB.Preload("Profile").Find(&users)
	c.JSON(http.StatusOK, users)
}

// fuction for get a paricular user by id
func GetUserbyId(c *gin.Context) {
	id := c.Param("id")
	var user models.User
	result := config.DB.Preload("Profile").First(&user, id)

	if result.Error != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "user not found"})
		return
	}
	c.JSON(http.StatusOK, user)
}

// function for create a new user
func CreateUser(c *gin.Context) {
	var user models.User
	if err := c.ShouldBindJSON(&user); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	config.DB.Create(&user)
	c.JSON(http.StatusCreated, user)
}

// function for update a user
func Update(c *gin.Context) {
	id := c.Param("id")
	var user models.User

	if err := config.DB.First(&user, id); err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "user not found"})
		return
	}
	if err := c.ShouldBindJSON(&user); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	config.DB.Save(&user)
	c.JSON(http.StatusOK, user)
}

// fuction for delete user
func DeleteUser(c *gin.Context) {
	id := c.Param("id")
	var user models.User

	if err := config.DB.Delete(&user, id).Error; err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "unable to delete user"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "user deleted successfully"})
}
