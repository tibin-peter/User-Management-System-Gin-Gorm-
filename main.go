package main

import (
	"UserManagement/config"
	"UserManagement/models"
	"UserManagement/routes"

	"github.com/gin-contrib/cors"
	"github.com/gin-contrib/sessions"
	"github.com/gin-contrib/sessions/cookie"
	"github.com/gin-gonic/gin"
)

func main() {
	r := gin.Default()
	r.Use(cors.Default())

	//connecting the db
	config.ConnectDatabase()
	config.DB.AutoMigrate(&models.User{}, &models.Profile{})

	//session store
	store := cookie.NewStore([]byte("key"))
	r.Use(sessions.Sessions("user", store))

	//setup routes
	routes.SetupRoutes(r)

	r.Run(":8080")
}
