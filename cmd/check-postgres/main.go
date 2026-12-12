
package main

import (
	"fmt"
	"log"

	"github.com/joho/godotenv"

	"tuition-manager/database"
)

func main() {
	if err := godotenv.Load(".env"); err != nil {
		log.Fatal("Could not load .env:", err)
	}

	db := database.ConnectPostgres()
	defer db.Close()

	var version string

	err := db.QueryRow("SELECT version()").Scan(&version)
	if err != nil {
		log.Fatal("Query failed:", err)
	}

	fmt.Println("PostgreSQL Connection Successful!")
	fmt.Println("Database Version:", version)
}
