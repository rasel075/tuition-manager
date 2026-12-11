
package main

import (
    "fmt"
    "log"
    "os"

    "golang.org/x/crypto/bcrypt"
    "tuition-manager/database"
)

func main() {
    email := os.Getenv("ADMIN_EMAIL")
    password := os.Getenv("ADMIN_PASSWORD")

    if email == "" || password == "" {
        log.Fatal("ADMIN_EMAIL and ADMIN_PASSWORD are required")
    }

    if len(password) < 8 {
        log.Fatal("Password must be at least 8 characters")
    }
    wd, _ := os.Getwd()
    fmt.Println("Current working directory:", wd)
    
    db := database.InitDB()
    defer db.Close()

    var role, status string

    err := db.QueryRow(
        "SELECT role, status FROM users WHERE email = ?",
        email,
    ).Scan(&role, &status)

    if err != nil {
        log.Fatal("Admin account not found: ", err)
    }

    if role != "admin" {
        log.Fatal("This account is not an admin")
    }

    if status != "active" {
        log.Fatal("Admin account is inactive")
    }

    hash, err := bcrypt.GenerateFromPassword(
        []byte(password),
        bcrypt.DefaultCost,
    )
    if err != nil {
        log.Fatal(err)
    }

    _, err = db.Exec(`
        UPDATE users
        SET password_hash = ?, updated_at = CURRENT_TIMESTAMP
        WHERE email = ? AND role = 'admin'
    `, string(hash), email)

    if err != nil {
        log.Fatal("Password reset failed: ", err)
    }

    fmt.Println("Admin password reset successfully!")
}
