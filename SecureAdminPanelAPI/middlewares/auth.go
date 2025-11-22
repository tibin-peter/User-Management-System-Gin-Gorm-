package middlewares

import (
	"SecureAdminPanelAPI/utils"
	"net/http"

	"github.com/gin-gonic/gin"
)

func Auth(c *gin.Context) {
	t, err := c.Cookie("access_token")

	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "missing token"})
		c.Abort()
		return
	}
	claims, ok := utils.ValidateToken(t)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "invalid token"})
		c.Abort()
		return
	}
	c.Set("email", claims.Email)
	c.Set("role", claims.Role)
	c.Next()
}
