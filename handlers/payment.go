package handlers

import (
	"database/sql"
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
	"tuition-manager/models"
)

// Create Payment with Advance Credit Allocation
func CreatePayment(db *sql.DB) gin.HandlerFunc {
	return func(c *gin.Context) {

		var payment models.Payment

		if err := c.ShouldBindJSON(&payment); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{
				"error": "Invalid payment data",
			})
			return
		}

// Get authenticated teacher ID
teacherID, ok := getTeacherID(c)
if !ok {
    c.JSON(http.StatusUnauthorized, gin.H{
        "error": "Authentication required",
    })
    return
}

		// Validate payment information
		if payment.StudentID <= 0 ||
			payment.Amount <= 0 ||
			payment.Month < 1 ||
			payment.Month > 12 ||
			payment.Year < 2000 ||
			payment.PaymentDate == "" {

			c.JSON(http.StatusBadRequest, gin.H{
				"error": "Invalid payment information",
			})
			return
		}

		// Validate payment date
		if _, err := time.Parse("2006-01-02", payment.PaymentDate); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{
				"error": "Invalid payment date. Use YYYY-MM-DD",
			})
			return
		}

		// Start database transaction
		tx, err := db.BeginTx(c.Request.Context(), nil)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{
				"error": "Failed to start payment transaction",
			})
			return
		}
		defer tx.Rollback()

		// Get student's monthly fee and joining date
		var monthlyFee int
		var joiningDate string

		err = tx.QueryRow(`
    SELECT monthly_fee, joining_date
    FROM students
    WHERE id = ? AND user_id = ?
`, payment.StudentID, teacherID).Scan(&monthlyFee, &joiningDate)


		if err == sql.ErrNoRows {
			c.JSON(http.StatusNotFound, gin.H{
				"error": "Student not found",
			})
			return
		}

		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{
				"error": "Failed to retrieve student information",
			})
			return
		}

		// Validate monthly fee
		if monthlyFee <= 0 {
			c.JSON(http.StatusBadRequest, gin.H{
				"error": "Student monthly fee must be greater than zero",
			})
			return
		}

		// Parse student's joining date
		joiningTime, err := time.Parse("2006-01-02", joiningDate)

		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{
				"error": "Invalid student joining date",
			})
			return
		}

		// Start allocation from joining month
		currentMonth := time.Date(
			joiningTime.Year(),
			joiningTime.Month(),
			1, 0, 0, 0, 0,
			time.UTC,
		)

		// Insert original payment
		result, err := tx.Exec(`
			INSERT INTO payments
			(student_id, amount, payment_date, month, year, note)
			VALUES (?, ?, ?, ?, ?, ?)
		`,
			payment.StudentID,
			payment.Amount,
			payment.PaymentDate,
			payment.Month,
			payment.Year,
			payment.Note,
		)

		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{
				"error": "Failed to record payment",
			})
			return
		}

		id, err := result.LastInsertId()
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{
				"error": "Failed to retrieve payment ID",
			})
			return
		}

		payment.ID = int(id)

		// Allocate payment to the selected month and future months
		remaining := payment.Amount

		for remaining > 0 {

			month := int(currentMonth.Month())
			year := currentMonth.Year()

			// Calculate amount already allocated for this month
			var alreadyAllocated int

			err = tx.QueryRow(`
				SELECT COALESCE(SUM(pa.amount), 0)
				FROM payment_allocations pa
				JOIN payments p ON p.id = pa.payment_id
				WHERE p.student_id = ?
				AND pa.month = ?
				AND pa.year = ?
			`,
				payment.StudentID,
				month,
				year,
			).Scan(&alreadyAllocated)

			if err != nil {
				c.JSON(http.StatusInternalServerError, gin.H{
					"error": "Failed to calculate monthly allocation",
				})
				return
			}

			// Calculate remaining fee for this month
			available := monthlyFee - alreadyAllocated

			if available > 0 {

				allocation := remaining

				if allocation > available {
					allocation = available
				}

				// Save monthly allocation
				_, err = tx.Exec(`
					INSERT INTO payment_allocations
					(payment_id, amount, month, year)
					VALUES (?, ?, ?, ?)
				`,
					payment.ID,
					allocation,
					month,
					year,
				)

				if err != nil {
					c.JSON(http.StatusInternalServerError, gin.H{
						"error": "Failed to allocate payment",
					})
					return
				}

				remaining -= allocation
			}

			// Move to the next month
			currentMonth = currentMonth.AddDate(0, 1, 0)
		}

		// Commit transaction
		if err := tx.Commit(); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{
				"error": "Failed to complete payment transaction",
			})
			return
		}

		c.JSON(http.StatusCreated, gin.H{
			"message": "Payment recorded and allocated successfully",
			"payment": payment,
		})
	}
}

// Get All Payments
func GetPayments(db *sql.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		teacherID, ok := getTeacherID(c)
if !ok {
    c.JSON(http.StatusUnauthorized, gin.H{
        "error": "Authentication required",
    })
    return
}


		rows, err := db.Query(`
    SELECT p.id, p.student_id, p.amount,
           p.payment_date, p.month, p.year, p.note
    FROM payments p
    JOIN students s ON s.id = p.student_id
    WHERE s.user_id = ?
    ORDER BY p.payment_date DESC, p.id DESC
`, teacherID)

		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{
				"error": err.Error(),
			})
			return
		}
		defer rows.Close()

		payments := []models.Payment{}

		for rows.Next() {
			var p models.Payment

			err := rows.Scan(
				&p.ID,
				&p.StudentID,
				&p.Amount,
				&p.PaymentDate,
				&p.Month,
				&p.Year,
				&p.Note,
			)

			if err != nil {
				c.JSON(http.StatusInternalServerError, gin.H{
					"error": err.Error(),
				})
				return
			}

			payments = append(payments, p)
		}

		if err := rows.Err(); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{
				"error": err.Error(),
			})
			return
		}

		c.JSON(http.StatusOK, gin.H{
			"payments": payments,
		})
	}
}

// Get Single Payment
func GetPayment(db *sql.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		teacherID, ok := getTeacherID(c)
if !ok {
    c.JSON(http.StatusUnauthorized, gin.H{
        "error": "Authentication required",
    })
    return
}

		id, err := strconv.Atoi(c.Param("id"))

		if err != nil || id <= 0 {
			c.JSON(http.StatusBadRequest, gin.H{
				"error": "Invalid payment ID",
			})
			return
		}

		var p models.Payment

		err = db.QueryRow(`
    SELECT p.id, p.student_id, p.amount,
           p.payment_date, p.month, p.year, p.note
    FROM payments p
    JOIN students s ON s.id = p.student_id
    WHERE p.id = ? AND s.user_id = ?
`, id, teacherID).Scan(
			&p.ID,
			&p.StudentID,
			&p.Amount,
			&p.PaymentDate,
			&p.Month,
			&p.Year,
			&p.Note,
		)

		if err == sql.ErrNoRows {
			c.JSON(http.StatusNotFound, gin.H{
				"error": "Payment not found",
			})
			return
		}

		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{
				"error": err.Error(),
			})
			return
		}

		c.JSON(http.StatusOK, gin.H{
			"payment": p,
		})
	}
}

// Get Student Payment History
func GetStudentPayments(db *sql.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		teacherID, ok := getTeacherID(c)
if !ok {
    c.JSON(http.StatusUnauthorized, gin.H{
        "error": "Authentication required",
    })
    return
}

		studentID, err := strconv.Atoi(c.Param("id"))

		if err != nil || studentID <= 0 {
			c.JSON(http.StatusBadRequest, gin.H{
				"error": "Invalid student ID",
			})
			return
		}

		// Check student belongs to authenticated teacher
var id int

err = db.QueryRow(
    `SELECT id FROM students WHERE id = ? AND user_id = ?`,
    studentID,
    teacherID,
).Scan(&id)

		if err == sql.ErrNoRows {
			c.JSON(http.StatusNotFound, gin.H{
				"error": "Student not found",
			})
			return
		}

		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{
				"error": err.Error(),
			})
			return
		}

		rows, err := db.Query(`
            SELECT id, student_id, amount,
                   payment_date, month, year, note
            FROM payments
            WHERE student_id = ?
            ORDER BY year DESC, month DESC, id DESC
        `, studentID)

		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{
				"error": err.Error(),
			})
			return
		}
		defer rows.Close()

		payments := []models.Payment{}

		for rows.Next() {
			var p models.Payment

			err := rows.Scan(
				&p.ID,
				&p.StudentID,
				&p.Amount,
				&p.PaymentDate,
				&p.Month,
				&p.Year,
				&p.Note,
			)

			if err != nil {
				c.JSON(http.StatusInternalServerError, gin.H{
					"error": err.Error(),
				})
				return
			}

			payments = append(payments, p)
		}

		if err := rows.Err(); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{
				"error": err.Error(),
			})
			return
		}

		c.JSON(http.StatusOK, gin.H{
			"student_id": studentID,
			"payments":   payments,
		})
	}
}

// Delete payment
func DeletePayment(db *sql.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		teacherID, ok := getTeacherID(c)
if !ok {
    c.JSON(http.StatusUnauthorized, gin.H{
        "error": "Authentication required",
    })
    return
}
		id, err := strconv.Atoi(c.Param("id"))

		if err != nil || id <= 0 {
			c.JSON(http.StatusBadRequest, gin.H{
				"error": "Invalid payment ID",
			})
			return
		}

		result, err := db.Exec(`
    DELETE FROM payments
    WHERE id = ?
    AND student_id IN (
        SELECT id FROM students WHERE user_id = ?
    )
`, id, teacherID)

		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{
				"error": "Failed to delete payment",
			})
			return
		}

		rowsAffected, err := result.RowsAffected()
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{
				"error": "Failed to verify payment deletion",
			})
			return
		}

		if rowsAffected == 0 {
			c.JSON(http.StatusNotFound, gin.H{
				"error": "Payment not found",
			})
			return
		}

		c.JSON(http.StatusOK, gin.H{
			"message": "Payment deleted successfully",
		})
	}
}
