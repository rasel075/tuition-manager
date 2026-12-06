
package main

import (
	"log"

	"tuition-manager/database"
	"tuition-manager/handlers"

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

	// Register Student API Routes
	api := router.Group("/api")
	{
		api.POST("/students", handlers.CreateStudent(db))
		api.GET("/students", handlers.GetStudents(db))
		api.GET("/students/:id", handlers.GetStudent(db))
		api.PUT("/students/:id", handlers.UpdateStudent(db))
		api.DELETE("/students/:id", handlers.DeleteStudent(db))

		// Payment API Routes
		api.POST("/payments", handlers.CreatePayment(db))
		api.GET("/payments", handlers.GetPayments(db))
		api.GET("/payments/:id", handlers.GetPayment(db))
		api.GET("/students/:id/payments", handlers.GetStudentPayments(db))
	}

	// Start Server
	log.Println("Tuition Manager server running at http://localhost:8080")

	if err := router.Run(":8080"); err != nil {
		log.Fatal("Failed to start server:", err)
	}
}
