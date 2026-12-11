
package main

import (
	"fmt"
	"log"
	"os"
	"strings"

	"golang.org/x/crypto/bcrypt"

	"tuition-manager/database"
)

func main() {
	name := strings.TrimSpace(os.Getenv("ADMIN_NAME"))
	email := strings.ToLower(strings.TrimSpace(os.Getenv("ADMIN_EMAIL")))
	password := os.Getenv("ADMIN_PASSWORD")

	if name == "" || email == "" || password == "" {
		log.Fatal("ADMIN_NAME, ADMIN_EMAIL and ADMIN_PASSWORD are required")
	}

	if len(password) < 8 {
		log.Fatal("Password must be at least 8 characters")
	}

	db := database.InitDB()
	defer db.Close()

	var adminCount int
	err := db.QueryRow(
		"SELECT COUNT(*) FROM users WHERE role = 'admin'",
	).Scan(&adminCount)

	if err != nil {
		log.Fatal("Failed to check admin account:", err)
	}

	if adminCount > 0 {
		log.Fatal("An admin account already exists")
	}

	var existingUser int
	err = db.QueryRow(
		"SELECT COUNT(*) FROM users WHERE email = ?",
		email,
	).Scan(&existingUser)

	if err != nil {
		log.Fatal("Failed to check email:", err)
	}

	if existingUser > 0 {
		log.Fatal("This email is already registered")
	}

	hashedPassword, err := bcrypt.GenerateFromPassword(
		[]byte(password),
		bcrypt.DefaultCost,
	)

	if err != nil {
		log.Fatal("Failed to hash password:", err)
	}

	_, err = db.Exec(`
		INSERT INTO users (name, email, password_hash, role, status)
		VALUES (?, ?, ?, 'admin', 'active')
	`, name, email, string(hashedPassword))

	if err != nil {
		log.Fatal("Failed to create admin:", err)
	}

	fmt.Println("Admin account created successfully!")
}
