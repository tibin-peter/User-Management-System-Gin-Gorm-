package routes

import (
	"UserManagement/controllers"
	"UserManagement/middlewares"

	"github.com/gin-gonic/gin"
)

func SetupRoutes(router *gin.Engine) {

	auth := router.Group("/auth")
	{
		auth.POST("/register", controllers.Register)
		auth.POST("/login", controllers.Login)
		auth.GET("/logout", controllers.Logout)
		auth.GET("/session", controllers.GetSession)
	}

	users := router.Group("/users")
	users.Use(middlewares.AuthRequired())
	{
		users.GET("/", controllers.GetUsers)
		users.GET("/:id", controllers.GetUserbyId)
		users.POST("/", controllers.CreateUser)
		users.PUT("/:id", controllers.Update)
		users.DELETE("/:id", controllers.DeleteUser)
	}

}
