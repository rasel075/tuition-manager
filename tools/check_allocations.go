package main

import (
	"database/sql"
	"fmt"
	"log"

	_ "modernc.org/sqlite"
)

func main() {
	db, err := sql.Open("sqlite", "./tuition.db")
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	rows, err := db.Query(`
		SELECT
			p.student_id,
			p.id,
			p.amount,
			p.payment_date,
			p.note,
			pa.month,
			pa.year,
			pa.amount
		FROM payments p
		LEFT JOIN payment_allocations pa
			ON p.id = pa.payment_id
		WHERE p.student_id IN (7, 8, 9)
		ORDER BY p.student_id, p.id, pa.year, pa.month
	`)
	if err != nil {
		log.Fatal(err)
	}
	defer rows.Close()

	fmt.Println("Student | Payment ID | Payment | Date | Note | Month | Year | Allocated")
	fmt.Println("-----------------------------------------------------------------------")

	for rows.Next() {
		var studentID, paymentID, paymentAmount int
		var paymentDate, note sql.NullString
		var month, year, allocated sql.NullInt64

		err := rows.Scan(
			&studentID,
			&paymentID,
			&paymentAmount,
			&paymentDate,
			&note,
			&month,
			&year,
			&allocated,
		)
		if err != nil {
			log.Fatal(err)
		}

		fmt.Printf(
			"%d | %d | %d | %s | %s | %d | %d | %d\n",
			studentID,
			paymentID,
			paymentAmount,
			paymentDate.String,
			note.String,
			month.Int64,
			year.Int64,
			allocated.Int64,
		)
	}

	if err := rows.Err(); err != nil {
		log.Fatal(err)
	}
}
