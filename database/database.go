package database

import (
	"database/sql"
	"log"

	_ "modernc.org/sqlite"
)

// Checks whether a column already exists in a table.
func columnExists(db *sql.DB, tableName, columnName string) bool {
	rows, err := db.Query("PRAGMA table_info(" + tableName + ")")
	if err != nil {
		log.Fatal("Table information query failed:", err)
	}
	defer rows.Close()

	for rows.Next() {
		var cid, notNull, primaryKey int
		var name, dataType string
		var defaultValue sql.NullString

		err := rows.Scan(
			&cid,
			&name,
			&dataType,
			&notNull,
			&defaultValue,
			&primaryKey,
		)
		if err != nil {
			log.Fatal("Column information scan failed:", err)
		}

		if name == columnName {
			return true
		}
	}

	if err := rows.Err(); err != nil {
		log.Fatal("Column information iteration failed:", err)
	}

	return false
}

func InitDB() *sql.DB {
	db, err := sql.Open("sqlite", "./tuition.db")
	if err != nil {
		log.Fatal("Database connection failed:", err)
	}

	db.SetMaxOpenConns(1)

	if err := db.Ping(); err != nil {
		log.Fatal("Database ping failed:", err)
	}

	log.Println("Database connected successfully!")

	// Enable foreign key support.
	_, err = db.Exec("PRAGMA foreign_keys = ON")
	if err != nil {
		log.Fatal("Foreign key configuration failed:", err)
	}

	// Create users table.
	usersTable := `
	CREATE TABLE IF NOT EXISTS users (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		name TEXT NOT NULL,
		email TEXT NOT NULL UNIQUE,
		phone TEXT,
		password_hash TEXT NOT NULL,
		role TEXT NOT NULL DEFAULT 'teacher',
		status TEXT NOT NULL DEFAULT 'active',
		created_at TEXT DEFAULT CURRENT_TIMESTAMP,
		updated_at TEXT DEFAULT CURRENT_TIMESTAMP
	);
	`

	_, err = db.Exec(usersTable)
	if err != nil {
		log.Fatal("Users table creation failed:", err)
	}

	// Create sessions table.
	sessionsTable := `
	CREATE TABLE IF NOT EXISTS sessions (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		user_id INTEGER NOT NULL,
		token_hash TEXT NOT NULL UNIQUE,
		expires_at TEXT NOT NULL,
		created_at TEXT DEFAULT CURRENT_TIMESTAMP,

		FOREIGN KEY (user_id)
		REFERENCES users(id)
		ON DELETE CASCADE
	);
	`

	_, err = db.Exec(sessionsTable)
	if err != nil {
		log.Fatal("Sessions table creation failed:", err)
	}

	// Create password reset tokens table.
	passwordResetTable := `
	CREATE TABLE IF NOT EXISTS password_reset_tokens (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		user_id INTEGER NOT NULL,
		token_hash TEXT NOT NULL UNIQUE,
		expires_at TEXT NOT NULL,
		used_at TEXT,
		created_at TEXT DEFAULT CURRENT_TIMESTAMP,

		FOREIGN KEY (user_id)
		REFERENCES users(id)
		ON DELETE CASCADE
	);
	`

	_, err = db.Exec(passwordResetTable)
	if err != nil {
		log.Fatal("Password reset tokens table creation failed:", err)
	}

	// Create students table.
	studentsTable := `
	CREATE TABLE IF NOT EXISTS students (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		user_id INTEGER,
		name TEXT NOT NULL,
		phone TEXT,
		class TEXT,
		school TEXT,
		subject TEXT,
		monthly_fee INTEGER NOT NULL,
		joining_date TEXT NOT NULL,
		status TEXT DEFAULT 'active',

		FOREIGN KEY (user_id)
		REFERENCES users(id)
		ON DELETE CASCADE
	);
	`

	_, err = db.Exec(studentsTable)
	if err != nil {
		log.Fatal("Students table creation failed:", err)
	}

	// Migrate existing students table.
	// Existing student records will initially have NULL user_id.
	if !columnExists(db, "students", "user_id") {
		_, err = db.Exec(`
			ALTER TABLE students
			ADD COLUMN user_id INTEGER REFERENCES users(id)
			ON DELETE CASCADE
		`)
		if err != nil {
			log.Fatal("Student user_id migration failed:", err)
		}
	}

	// Create payments table.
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

	_, err = db.Exec(paymentsTable)
	if err != nil {
		log.Fatal("Payments table creation failed:", err)
	}

	// Create payment allocations table.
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

	_, err = db.Exec(allocationsTable)
	if err != nil {
		log.Fatal("Payment allocations table creation failed:", err)
	}

	// Create indexes.
	indexes := []string{
		`CREATE INDEX IF NOT EXISTS idx_allocations_month_year
     ON payment_allocations(month, year)`,

		`CREATE INDEX IF NOT EXISTS idx_students_user_id
     ON students(user_id)`,

		`CREATE INDEX IF NOT EXISTS idx_users_email
     ON users(email)`,

		`CREATE INDEX IF NOT EXISTS idx_sessions_user_id
     ON sessions(user_id)`,
	}

	for _, query := range indexes {
		if _, err := db.Exec(query); err != nil {
			log.Fatal("Database index creation failed:", err)
		}
	}

	log.Println("Database tables and migrations completed successfully!")

	return db
}
