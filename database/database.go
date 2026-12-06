
package database

import (
    "database/sql"
    "log"

    _ "modernc.org/sqlite"
)

func InitDB() *sql.DB {

    db, err := sql.Open("sqlite", "./tuition.db")
    if err != nil {
        log.Fatal("Database connection failed:", err)
    }

    if err := db.Ping(); err != nil {
        log.Fatal("Database ping failed:", err)
    }

    log.Println("Database connected successfully!")

    // Enable foreign key support
    _, err = db.Exec("PRAGMA foreign_keys = ON")
    if err != nil {
        log.Fatal(err)
    }

    // Create students table
    studentsTable := `
    CREATE TABLE IF NOT EXISTS students (
        id INTEGER PRIMARY KEY AUTOINCREMENT,
        name TEXT NOT NULL,
        phone TEXT,
        class TEXT,
        school TEXT,
        subject TEXT,
        monthly_fee INTEGER NOT NULL,
        joining_date TEXT NOT NULL,
        status TEXT DEFAULT 'active'
    );
    `

    // Create payments table
    paymentsTable := `
    CREATE TABLE IF NOT EXISTS payments (
        id INTEGER PRIMARY KEY AUTOINCREMENT,
        student_id INTEGER NOT NULL,
        amount INTEGER NOT NULL,
        payment_date TEXT NOT NULL,
        month INTEGER NOT NULL,
        year INTEGER NOT NULL,
        note TEXT,

        FOREIGN KEY (student_id)
        REFERENCES students(id)
        ON DELETE CASCADE
    );
    `

    // Execute students table query
    _, err = db.Exec(studentsTable)
    if err != nil {
        log.Fatal("Students table creation failed:", err)
    }

    // Execute payments table query
    _, err = db.Exec(paymentsTable)
    if err != nil {
        log.Fatal("Payments table creation failed:", err)
    }

    log.Println("Database tables created successfully!")

    return db
}
