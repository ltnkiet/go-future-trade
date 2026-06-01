package main

import (
	"go-future-trade/internal/auth"
	"go-future-trade/internal/datasource"
	"go-future-trade/internal/models"
	"go-future-trade/internal/user"

	"github.com/gin-gonic/gin"
)

func main() {
	db := datasource.NewPostgresDB()
	db.AutoMigrate(&models.User{})

	userService := user.NewUserService(db)
	authService := auth.NewAuthService(userService)

	router := gin.Default()

	auth.NewAuthHandler(authService).RegisterRoutes(router.Group("/auth"))
	user.NewUserHandler(userService).RegisterRoutes(router.Group("/users"))

	router.Run(":8080")
}
