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

	// Keep a single connection for SQLite foreign key settings
	db.SetMaxOpenConns(1)

	if err := db.Ping(); err != nil {
		log.Fatal("Database ping failed:", err)
	}

	log.Println("Database connected successfully!")

	// Enable foreign key support
	_, err = db.Exec("PRAGMA foreign_keys = ON")
	if err != nil {
		log.Fatal("Foreign key configuration failed:", err)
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

	// Create payment allocations table
	allocationsTable := `
	CREATE TABLE IF NOT EXISTS payment_allocations (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		payment_id INTEGER NOT NULL,
		amount INTEGER NOT NULL CHECK (amount > 0),
		month INTEGER NOT NULL CHECK (month BETWEEN 1 AND 12),
		year INTEGER NOT NULL,

		FOREIGN KEY (payment_id)
		REFERENCES payments(id)
		ON DELETE CASCADE,

		UNIQUE(payment_id, month, year)
	);
	`

	// Create students table
	_, err = db.Exec(studentsTable)
	if err != nil {
		log.Fatal("Students table creation failed:", err)
	}

	// Create payments table
	_, err = db.Exec(paymentsTable)
	if err != nil {
		log.Fatal("Payments table creation failed:", err)
	}

	// Create payment allocations table
	_, err = db.Exec(allocationsTable)
	if err != nil {
		log.Fatal("Payment allocations table creation failed:", err)
	}

	// Create index for faster monthly allocation queries
	_, err = db.Exec(`
		CREATE INDEX IF NOT EXISTS idx_allocations_month_year
		ON payment_allocations(month, year)
	`)
	if err != nil {
		log.Fatal("Payment allocation index creation failed:", err)
	}

	// Migrate existing payments into payment allocations
	_, err = db.Exec(`
		INSERT INTO payment_allocations
			(payment_id, amount, month, year)
		SELECT
			p.id,
			p.amount,
			p.month,
			p.year
		FROM payments p
		WHERE NOT EXISTS (
			SELECT 1
			FROM payment_allocations pa
			WHERE pa.payment_id = p.id
			AND pa.month = p.month
			AND pa.year = p.year
		)
	`)
	if err != nil {
		log.Fatal("Existing payment migration failed:", err)
	}

	log.Println("Database tables and migrations completed successfully!")

	return db
}
