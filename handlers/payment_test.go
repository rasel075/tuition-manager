package handlers

import (
	"bytes"
	"database/sql"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	_ "modernc.org/sqlite"
)

func setupPaymentTestDB(t *testing.T) *sql.DB {
	db, err := sql.Open("sqlite", ":memory:")
	if err != nil {
		t.Fatal(err)
	}

	db.SetMaxOpenConns(1)

	schema := `
	CREATE TABLE students (
    id INTEGER PRIMARY KEY,
    user_id INTEGER NOT NULL,
    monthly_fee INTEGER NOT NULL,
    joining_date TEXT NOT NULL
	);

	CREATE TABLE payments (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		student_id INTEGER NOT NULL,
		amount INTEGER NOT NULL,
		payment_date TEXT NOT NULL,
		month INTEGER NOT NULL,
		year INTEGER NOT NULL,
		note TEXT
	);

	CREATE TABLE payment_allocations (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		payment_id INTEGER NOT NULL,
		amount INTEGER NOT NULL CHECK(amount > 0),
		month INTEGER NOT NULL,
		year INTEGER NOT NULL,
		UNIQUE(payment_id, month, year)
	);

	INSERT INTO students (id, user_id, monthly_fee, joining_date)
	VALUES (1, 1, 1500, '2026-07-01');
	`

	if _, err := db.Exec(schema); err != nil {
		db.Close()
		t.Fatal(err)
	}

	t.Cleanup(func() {
		db.Close()
	})

	return db
}

func makePaymentRequest(
	t *testing.T,
	db *sql.DB,
	body string,
) int {
	t.Helper()

	gin.SetMode(gin.TestMode)

	router := gin.New()

router.Use(func(c *gin.Context) {
    c.Set("user_id", int64(1))
    c.Next()
})

router.POST("/api/payments", CreatePayment(db))

	req := httptest.NewRequest(
		http.MethodPost,
		"/api/payments",
		bytes.NewBufferString(body),
	)

	req.Header.Set("Content-Type", "application/json")

	recorder := httptest.NewRecorder()
	router.ServeHTTP(recorder, req)

	return recorder.Code
}

func TestCreatePaymentFIFO(t *testing.T) {
	db := setupPaymentTestDB(t)

	// First payment: 5000
	status := makePaymentRequest(
		t,
		db,
		`{
			"student_id": 1,
			"amount": 5000,
			"payment_date": "2026-09-08",
			"month": 9,
			"year": 2026,
			"note": "First payment"
		}`,
	)

	if status != http.StatusCreated {
		t.Fatalf("Expected status 201, got %d", status)
	}

	// Second payment: 3000
	status = makePaymentRequest(
		t,
		db,
		`{
			"student_id": 1,
			"amount": 3000,
			"payment_date": "2026-12-08",
			"month": 12,
			"year": 2026,
			"note": "Second payment"
		}`,
	)

	if status != http.StatusCreated {
		t.Fatalf("Expected status 201, got %d", status)
	}

	rows, err := db.Query(`
		SELECT pa.month, pa.year, SUM(pa.amount)
		FROM payment_allocations pa
		JOIN payments p ON p.id = pa.payment_id
		WHERE p.student_id = 1
		GROUP BY pa.year, pa.month
		ORDER BY pa.year, pa.month
	`)
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()

	type Allocation struct {
		Month  int
		Year   int
		Amount int
	}

	var actual []Allocation

	for rows.Next() {
		var a Allocation

		if err := rows.Scan(
			&a.Month,
			&a.Year,
			&a.Amount,
		); err != nil {
			t.Fatal(err)
		}

		actual = append(actual, a)
	}

	if err := rows.Err(); err != nil {
		t.Fatal(err)
	}

	expected := []Allocation{
		{7, 2026, 1500},
		{8, 2026, 1500},
		{9, 2026, 1500},
		{10, 2026, 1500},
		{11, 2026, 1500},
		{12, 2026, 500},
	}

	if len(actual) != len(expected) {
		t.Fatalf(
			"Expected %d monthly allocations, got %d",
			len(expected), len(actual),
		)
	}

	for i, want := range expected {
		got := actual[i]

		if got != want {
			t.Errorf(
				"Allocation %d: expected %+v, got %+v",
				i, want, got,
			)
		}
	}
}

func TestCreatePaymentPartialAllocation(t *testing.T) {
	db := setupPaymentTestDB(t)

	// First payment: 2000
	status := makePaymentRequest(
		t,
		db,
		`{
			"student_id": 1,
			"amount": 2000,
			"payment_date": "2026-07-08",
			"month": 7,
			"year": 2026
		}`,
	)

	if status != http.StatusCreated {
		t.Fatalf("Expected status 201, got %d", status)
	}

	// Second payment: 1000
	status = makePaymentRequest(
		t,
		db,
		`{
			"student_id": 1,
			"amount": 1000,
			"payment_date": "2026-08-08",
			"month": 8,
			"year": 2026
		}`,
	)

	if status != http.StatusCreated {
		t.Fatalf("Expected status 201, got %d", status)
	}

	var july, august int

	err := db.QueryRow(`
		SELECT COALESCE(SUM(pa.amount), 0)
		FROM payment_allocations pa
		JOIN payments p ON p.id = pa.payment_id
		WHERE p.student_id = 1
		AND pa.month = 7 AND pa.year = 2026
	`).Scan(&july)

	if err != nil {
		t.Fatal(err)
	}

	err = db.QueryRow(`
		SELECT COALESCE(SUM(pa.amount), 0)
		FROM payment_allocations pa
		JOIN payments p ON p.id = pa.payment_id
		WHERE p.student_id = 1
		AND pa.month = 8 AND pa.year = 2026
	`).Scan(&august)

	if err != nil {
		t.Fatal(err)
	}

	if july != 1500 {
		t.Errorf("Expected July payment 1500, got %d", july)
	}

	if august != 1500 {
		t.Errorf("Expected August payment 1500, got %d", august)
	}
}

func TestCreatePaymentAdvanceAllocation(t *testing.T) {
	db := setupPaymentTestDB(t)

	status := makePaymentRequest(
		t,
		db,
		`{
			"student_id": 1,
			"amount": 5000,
			"payment_date": "2026-09-08",
			"month": 9,
			"year": 2026,
			"note": "Advance payment"
		}`,
	)

	if status != http.StatusCreated {
		t.Fatalf("Expected status 201, got %d", status)
	}

	expected := map[int]int{
		7:  1500,
		8:  1500,
		9:  1500,
		10: 500,
	}

	for month, expectedAmount := range expected {
		var actual int

		err := db.QueryRow(`
			SELECT COALESCE(SUM(pa.amount), 0)
			FROM payment_allocations pa
			JOIN payments p ON p.id = pa.payment_id
			WHERE p.student_id = 1
			AND pa.month = ?
			AND pa.year = 2026
		`, month).Scan(&actual)

		if err != nil {
			t.Fatal(err)
		}

		if actual != expectedAmount {
			t.Errorf(
				"Month %d: expected %d, got %d",
				month, expectedAmount, actual,
			)
		}
	}
}

func TestCreateMultiplePayments(t *testing.T) {
	db := setupPaymentTestDB(t)

	payments := []string{
		`{
			"student_id": 1,
			"amount": 2000,
			"payment_date": "2026-07-08",
			"month": 7,
			"year": 2026
		}`,
		`{
			"student_id": 1,
			"amount": 3000,
			"payment_date": "2026-08-08",
			"month": 8,
			"year": 2026
		}`,
	}

	for _, body := range payments {
		status := makePaymentRequest(t, db, body)

		if status != http.StatusCreated {
			t.Fatalf("Expected status 201, got %d", status)
		}
	}

	var totalPayments, totalAllocated int

	err := db.QueryRow(`
		SELECT COALESCE(SUM(amount), 0)
		FROM payments
		WHERE student_id = 1
	`).Scan(&totalPayments)

	if err != nil {
		t.Fatal(err)
	}

	err = db.QueryRow(`
		SELECT COALESCE(SUM(pa.amount), 0)
		FROM payment_allocations pa
		JOIN payments p ON p.id = pa.payment_id
		WHERE p.student_id = 1
	`).Scan(&totalAllocated)

	if err != nil {
		t.Fatal(err)
	}

	if totalPayments != 5000 {
		t.Errorf("Expected payments 5000, got %d", totalPayments)
	}

	if totalAllocated != totalPayments {
		t.Errorf(
			"Expected allocation %d, got %d",
			totalPayments, totalAllocated,
		)
	}
}

func TestCreateInvalidPayments(t *testing.T) {
	db := setupPaymentTestDB(t)

	testCases := []struct {
		name string
		body string
	}{
		{
			name: "Zero Amount",
			body: `{
				"student_id": 1,
				"amount": 0,
				"payment_date": "2026-07-08",
				"month": 7,
				"year": 2026
			}`,
		},
		{
			name: "Negative Amount",
			body: `{
				"student_id": 1,
				"amount": -500,
				"payment_date": "2026-07-08",
				"month": 7,
				"year": 2026
			}`,
		},
		{
			name: "Invalid Student ID",
			body: `{
				"student_id": 0,
				"amount": 1000,
				"payment_date": "2026-07-08",
				"month": 7,
				"year": 2026
			}`,
		},
		{
			name: "Invalid Date",
			body: `{
				"student_id": 1,
				"amount": 1000,
				"payment_date": "invalid-date",
				"month": 7,
				"year": 2026
			}`,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			status := makePaymentRequest(t, db, tc.body)

			if status != http.StatusBadRequest {
				t.Errorf(
					"Expected status 400, got %d",
					status,
				)
			}
		})
	}
}
