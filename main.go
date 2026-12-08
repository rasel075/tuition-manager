package main

import (
	"log"

	"tuition-manager/database"
	"tuition-manager/handlers"
	"tuition-manager/middleware"
	"tuition-manager/services"

	"github.com/gin-gonic/gin"
)

func main() {

	// Initialize Database
	db := database.InitDB()
	defer db.Close()

	// Create Gin Router
	router := gin.Default()

	// Load HTML Templates
	router.LoadHTMLGlob("templates/*.html")

	// Serve Static Files
	router.Static("/static", "./static")

	// Register Website Pages
	handlers.PageRoutes(router, db)

	// Initialize Authentication Service
	authService := services.NewAuthService(db)

	// Initialize Authentication Handler
	authHandler := handlers.NewAuthHandler(authService)

	// Register API Routes
	api := router.Group("/api")
	{
		// Authentication API Routes
		auth := api.Group("/auth")
		{
			auth.POST("/register", authHandler.Register)
			auth.POST("/login", authHandler.Login)
			auth.POST("/logout", authHandler.Logout)

			// Protected route
			auth.GET(
				"/me",
				middleware.AuthRequired(db),
				authHandler.Me,
			)
		}

		// Protected Student API Routes
students := api.Group("/students")
students.Use(middleware.AuthRequired(db))
{
    students.POST("", handlers.CreateStudent(db))
    students.GET("", handlers.GetStudents(db))
    students.GET("/:id", handlers.GetStudent(db))
    students.PUT("/:id", handlers.UpdateStudent(db))
    students.DELETE("/:id", handlers.DeleteStudent(db))
}
		// Payment API Routes
		api.POST("/payments", handlers.CreatePayment(db))
		api.GET("/payments", handlers.GetPayments(db))
		api.GET("/payments/:id", handlers.GetPayment(db))
		api.GET("/students/:id/payments", handlers.GetStudentPayments(db))
		api.DELETE("/payments/:id", handlers.DeletePayment(db))
	}

	// Start Server
	log.Println("Tuition Manager server running at http://localhost:8080")

	if err := router.Run(":8080"); err != nil {
		log.Fatal("Failed to start server:", err)
	}
}
