package controllers

import (
	"net/http"

	"github.com/gin-contrib/sessions"
	"github.com/gin-gonic/gin"
)

func GetSession(c *gin.Context) {
	session := sessions.Default(c)
	userID := session.Get("user_id")

	if userID == nil {
		c.JSON(http.StatusUnauthorized, gin.H{"message": "No session"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "session active",
		"user_id": userID,
	})
}
