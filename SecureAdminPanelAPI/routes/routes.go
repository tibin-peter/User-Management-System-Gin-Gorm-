package routes

import (
	"SecureAdminPanelAPI/controllers"
	"SecureAdminPanelAPI/middlewares"

	"github.com/gin-gonic/gin"
)

func RegisterRoutes() *gin.Engine {
	r := gin.Default()

	r.POST("/signup", controllers.Singup)
	r.POST("/login", controllers.Login)
	r.POST("/refresh", controllers.Refresh)
	r.POST("/logout", controllers.Logout)

	r.GET("/profile", middlewares.Auth, func(c *gin.Context) {
		c.JSON(200, gin.H{
			"email": c.GetString("email"),
			"role":  c.GetString("role"),
		})
	})

	admin := r.Group("/admin")
	admin.Use(middlewares.Auth, middlewares.Admin)
	{
		admin.GET("/users", controllers.AdminList)
		admin.POST("/users", controllers.AdminCreate)
		admin.PUT("/users/:id", controllers.AdminUPdate)
		admin.DELETE("/users/:id", controllers.AdminDelete)
	}

	return r
}
