
package main

import (
    "database/sql"
    "log"
    "net/http"

    "github.com/gin-gonic/gin"
    _ "modernc.org/sqlite"
)

func main() {
    // Connect to SQLite database
    db, err := sql.Open("sqlite", "./tuition.db")
    if err != nil {
        log.Fatal(err)
    }
    defer db.Close()

    // Check database connection
    if err := db.Ping(); err != nil {
        log.Fatal(err)
    }

    log.Println("Database connected successfully!")

    // Initialize Gin
    router := gin.Default()

    // Home route
    router.GET("/", func(c *gin.Context) {
        c.String(http.StatusOK, "Welcome to Tuition Manager!")
    })

    // Start server
    log.Println("Server running at http://localhost:8080")

    if err := router.Run(":8080"); err != nil {
        log.Fatal(err)
    }
}
