package main

import (
	"gin-todo-api/config"
	"gin-todo-api/models"
	"gin-todo-api/routes"

	"github.com/gin-gonic/gin"
)

func main() {
	// Connect to database
	config.ConnectDatabase()

	// Create/update tables
	config.DB.AutoMigrate(
		&models.User{},
		&models.Dividend{},
		&models.PasswordReset{},
		&models.Portfolio{},
	)

	// Initialize Gin
	r := gin.Default()

	// Register routes
	routes.SetupRoutes(r)

	// Start server
	r.Run(":8080")
}
