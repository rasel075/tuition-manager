package main

import (
	"database/sql"
	"flag"
	"fmt"
	"log"
	"time"

	_ "modernc.org/sqlite"
)

type Student struct {
	ID          int
	MonthlyFee  int
	JoiningDate string
}

type Payment struct {
	ID     int
	Amount int
}

func main() {
	studentID := flag.Int("student", 0, "Student ID to repair")
	all := flag.Bool("all", false, "Repair all students")
	flag.Parse()

	if (*studentID > 0) == *all {
		log.Fatal("Use either -student=ID or -all")
	}

	db, err := sql.Open("sqlite", "./tuition.db")
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	db.SetMaxOpenConns(1)

	if err := db.Ping(); err != nil {
		log.Fatal(err)
	}

	tx, err := db.Begin()
	if err != nil {
		log.Fatal(err)
	}
	defer tx.Rollback()

	var students []Student

	if *all {
		rows, err := tx.Query(`
			SELECT id, monthly_fee, joining_date
			FROM students
			ORDER BY id
		`)
		if err != nil {
			log.Fatal(err)
		}

		for rows.Next() {
			var s Student
			if err := rows.Scan(
				&s.ID, &s.MonthlyFee, &s.JoiningDate,
			); err != nil {
				rows.Close()
				log.Fatal(err)
			}
			students = append(students, s)
		}

		if err := rows.Err(); err != nil {
			rows.Close()
			log.Fatal(err)
		}
		rows.Close()
	} else {
		var s Student

		err := tx.QueryRow(`
			SELECT id, monthly_fee, joining_date
			FROM students
			WHERE id = ?
		`, *studentID).Scan(
			&s.ID, &s.MonthlyFee, &s.JoiningDate,
		)

		if err == sql.ErrNoRows {
			log.Fatal("Student not found")
		}
		if err != nil {
			log.Fatal(err)
		}

		students = append(students, s)
	}

	for _, student := range students {
		if student.MonthlyFee <= 0 {
			log.Fatalf("Invalid monthly fee for student %d", student.ID)
		}

		joiningTime, err := time.Parse(
			"2006-01-02", student.JoiningDate,
		)
		if err != nil {
			log.Fatalf("Invalid joining date for student %d: %v",
				student.ID, err)
		}

		rows, err := tx.Query(`
			SELECT id, amount
			FROM payments
			WHERE student_id = ?
			ORDER BY payment_date ASC, id ASC
		`, student.ID)
		if err != nil {
			log.Fatal(err)
		}

		var payments []Payment

		for rows.Next() {
			var p Payment
			if err := rows.Scan(&p.ID, &p.Amount); err != nil {
				rows.Close()
				log.Fatal(err)
			}
			if p.Amount <= 0 {
				rows.Close()
				log.Fatalf("Invalid payment amount: payment %d", p.ID)
			}
			payments = append(payments, p)
		}

		if err := rows.Err(); err != nil {
			rows.Close()
			log.Fatal(err)
		}
		rows.Close()

		// Remove only this student's old allocations.
		_, err = tx.Exec(`
			DELETE FROM payment_allocations
			WHERE payment_id IN (
				SELECT id FROM payments WHERE student_id = ?
			)
		`, student.ID)
		if err != nil {
			log.Fatal(err)
		}

		// Rebuild allocations in FIFO order.
		for _, payment := range payments {
			remaining := payment.Amount

			currentMonth := time.Date(
				joiningTime.Year(),
				joiningTime.Month(),
				1, 0, 0, 0, 0, time.UTC,
			)

			for remaining > 0 {
				month := int(currentMonth.Month())
				year := currentMonth.Year()

				var alreadyAllocated int

				err := tx.QueryRow(`
					SELECT COALESCE(SUM(pa.amount), 0)
					FROM payment_allocations pa
					JOIN payments p ON p.id = pa.payment_id
					WHERE p.student_id = ?
					AND pa.month = ?
					AND pa.year = ?
				`, student.ID, month, year).Scan(&alreadyAllocated)

				if err != nil {
					log.Fatal(err)
				}

				available := student.MonthlyFee - alreadyAllocated

				if available > 0 {
					allocation := remaining
					if allocation > available {
						allocation = available
					}

					_, err = tx.Exec(`
						INSERT INTO payment_allocations
						(payment_id, amount, month, year)
						VALUES (?, ?, ?, ?)
					`, payment.ID, allocation, month, year)

					if err != nil {
						log.Fatal(err)
					}

					remaining -= allocation
				}

				currentMonth = currentMonth.AddDate(0, 1, 0)
			}
		}

		fmt.Printf("Student %d: allocations rebuilt (%d payments)\n",
			student.ID, len(payments))
	}

	if err := tx.Commit(); err != nil {
		log.Fatal(err)
	}

	fmt.Println("Allocation repair completed successfully!")
}
