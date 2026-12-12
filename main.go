package main

import (
	"log"
	"time"


	"tuition-manager/database"
	"tuition-manager/handlers"
	"tuition-manager/middleware"
	"tuition-manager/services"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
)

func main() {

	 // Load environment variables
    if err := godotenv.Load(); err != nil {
        log.Println("Warning: .env file not found")
    }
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

	// Initialize Authentication
	authService := services.NewAuthService(db)
	authHandler := handlers.NewAuthHandler(authService)

	// Register API Routes
	api := router.Group("/api")

	// Authentication Routes
	auth := api.Group("/auth")
	{
		auth.POST("/register", authHandler.Register)
		auth.POST(
    "/login",
    middleware.RateLimit(10, 15*time.Minute),
    authHandler.Login,
)
		auth.POST("/logout", authHandler.Logout)

		// Forgot Password
		auth.POST(
    "/forgot-password",
    middleware.RateLimit(5, 15*time.Minute),
    authHandler.ForgotPassword,
)

		// Reset Password
		auth.POST("/reset-password", authHandler.ResetPassword)

		auth.GET("/me",
			middleware.AuthRequired(db),
			authHandler.Me,
		)

		// Update Own Profile
		auth.PUT("/profile",
			middleware.AuthRequired(db),
			authHandler.UpdateProfile,
		)
		// Change Own Password
		auth.PUT("/password",
			middleware.AuthRequired(db),
			authHandler.ChangePassword,
		)
	}

	admin := api.Group("/admin")
	admin.Use(
		middleware.AuthRequired(db),
		middleware.RequireRole("admin"),
	)
	{
		// Create Teacher
		admin.POST("/teachers", handlers.AdminCreateTeacher(db))

		// Edit Teacher
		admin.PUT("/teachers/:id", handlers.AdminUpdateTeacher(db))

		// Activate / Deactivate Teacher
		admin.PATCH("/teachers/:id/status", handlers.AdminUpdateTeacherStatus(db))

		// Reset Teacher Password
		admin.PUT("/teachers/:id/password", handlers.AdminResetTeacherPassword(db))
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

	// Protected Payment API Routes
	payments := api.Group("/payments")
	payments.Use(middleware.AuthRequired(db))
	{
		payments.POST("", handlers.CreatePayment(db))
		payments.GET("", handlers.GetPayments(db))
		payments.GET("/:id", handlers.GetPayment(db))
		payments.DELETE("/:id", handlers.DeletePayment(db))
	}

	// Protected Student Payment History
	studentPayments := api.Group("/students/:id/payments")
	studentPayments.Use(middleware.AuthRequired(db))
	{
		studentPayments.GET("", handlers.GetStudentPayments(db))
	}

	// Start Server
	log.Println("Tuition Manager server running at http://localhost:8080")

	if err := router.Run(":8080"); err != nil {
		log.Fatal("Failed to start server:", err)
	}
}
