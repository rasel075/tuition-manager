
package main

import (
    "log"

    "github.com/gin-gonic/gin"

    "tuition-manager/database"
)

func main() {

    // Initialize Database
    db := database.InitDB()
    defer db.Close()

    // Initialize Gin
    router := gin.Default()

    router.GET("/", func(c *gin.Context) {
        c.JSON(200, gin.H{
            "message": "Welcome to Tuition Manager API",
        })
    })

    log.Println("Server running on http://localhost:8080")

    if err := router.Run(":8080"); err != nil {
        log.Fatal(err)
    }
}
