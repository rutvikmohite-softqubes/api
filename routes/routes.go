package routes

import (
	"gin-todo-api/controllers"
	"gin-todo-api/middleware"

	"github.com/gin-gonic/gin"
)

func SetupRoutes(r *gin.Engine) {
	r.POST("/signup", controllers.Signup)
	r.POST("/login", controllers.Login)
	r.POST("/forgot-password", controllers.ForgotPassword)

	auth := r.Group("/")
	auth.Use(middleware.RateLimitMiddleware())
	auth.POST("/reset-password", controllers.ResetPassword)

	auth.Use(middleware.AuthMiddleware())
	auth.GET("/profile", controllers.Profile)
	auth.POST("/change-password", controllers.ChangePassword)
}
