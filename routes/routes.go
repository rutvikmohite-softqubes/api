package routes

import (
	"gin-todo-api/controllers"
	"gin-todo-api/middleware"
	"strings"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
)

func SetupRoutes(r *gin.Engine) {

	r.Use(cors.New(cors.Config{
		AllowOriginFunc: func(origin string) bool {
			if origin == "" {
				return true
			}
			return strings.HasPrefix(origin, "http://localhost") ||
				strings.HasPrefix(origin, "http://127.0.0.1") ||
				strings.HasPrefix(origin, "http://192.168.")
		},
		AllowMethods: []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowHeaders: []string{"Origin", "Content-Type", "Authorization"},
	}))

	r.POST("/signup", controllers.Signup)
	r.POST("/login", controllers.Login)
	r.POST("/forgot-password", controllers.ForgotPassword)

	auth := r.Group("/")
	//auth.Use(middleware.RateLimitMiddleware())
	//auth.POST("/reset-password", controllers.ResetPassword)

	auth.Use(middleware.AuthMiddleware())
	auth.GET("/profile", controllers.Profile)
	auth.POST("/change-password", controllers.ChangePassword)
	auth.POST("/add-divident", controllers.CreateDividend)

	auth.PUT("/dividend/:id", controllers.UpdateDividend)
	auth.DELETE("/dividend/:id", controllers.DeleteDividend)
	auth.GET("/dividends", controllers.GetDividends)

	portfolio := r.Group("/portfolio")
	portfolio.Use(middleware.AuthMiddleware())
	portfolio.POST("/create", controllers.CreatePortfolio)
	portfolio.PUT("/update/:id", controllers.UpdatePortfolio)
	portfolio.DELETE("/delete/:id", controllers.DeletePortfolio)
	portfolio.GET("", controllers.GetPortfolios)
}
