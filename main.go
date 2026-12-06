
package main

import (
    "log"

    "github.com/gin-gonic/gin"

    "tuition-manager/database"
    "tuition-manager/handlers"
)

func main() {

    // Initialize Database
    db := database.InitDB()
    defer db.Close()

    // Initialize Gin
    router := gin.Default()

    // Home Route
    router.GET("/", func(c *gin.Context) {
        c.JSON(200, gin.H{
            "message": "Welcome to Tuition Manager API",
        })
    })

    // Student API Routes
    api := router.Group("/api")
    {
        api.POST("/students", handlers.CreateStudent(db))
        api.GET("/students", handlers.GetStudents(db))
        api.GET("/students/:id", handlers.GetStudent(db))
        api.PUT("/students/:id", handlers.UpdateStudent(db))
        api.DELETE("/students/:id", handlers.DeleteStudent(db))
    }

    log.Println("Server running on http://localhost:8080")

    if err := router.Run(":8080"); err != nil {
        log.Fatal(err)
    }
}
