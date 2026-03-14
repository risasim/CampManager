package main

import (
	"server/api/controllers"
	"server/api/database"
	"server/api/middleware"
	"server/api/services"

	"github.com/gin-gonic/gin"
)

func main() {
	// 1. Initialize Database
	client := database.ConnectDB("mongodb://localhost:27017")
	db := client.Database("camp_manager_db")

	// 2. Initialize Services
	authService := services.NewAuthService(db, "your_jwt_secret", "google_client_id")

	// 3. Initialize Controller
	authController := &controllers.AuthController{AuthService: authService}

	r := gin.Default()

	// Public Routes
	r.POST("/auth/google", authController.GoogleLogin)

	// Protected Routes
	protected := r.Group("/api")
	protected.Use(middleware.AuthMiddleware("your_jwt_secret"))
	{
		protected.GET("/profile", func(c *gin.Context) {
			userID := c.MustGet("userID").(string)
			c.JSON(200, gin.H{"message": "Welcome!", "user_id": userID})
		})
	}

	r.Run(":8080")
}
