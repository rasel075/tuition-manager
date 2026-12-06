
package handlers

import (
    "database/sql"
    "net/http"
    "strconv"
    "time"

    "github.com/gin-gonic/gin"
    "tuition-manager/models"
)

// Create Payment
func CreatePayment(db *sql.DB) gin.HandlerFunc {
    return func(c *gin.Context) {

        var payment models.Payment

        if err := c.ShouldBindJSON(&payment); err != nil {
            c.JSON(http.StatusBadRequest, gin.H{
                "error": err.Error(),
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

        // Validate date format
        if _, err := time.Parse("2006-01-02", payment.PaymentDate); err != nil {
            c.JSON(http.StatusBadRequest, gin.H{
                "error": "Invalid payment date. Use YYYY-MM-DD",
            })
            return
        }

        // Check student exists
        var studentID int

        err := db.QueryRow(
            "SELECT id FROM students WHERE id = ?",
            payment.StudentID,
        ).Scan(&studentID)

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

        // Insert payment
        result, err := db.Exec(`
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
                "error": err.Error(),
            })
            return
        }

        id, err := result.LastInsertId()
        if err != nil {
            c.JSON(http.StatusInternalServerError, gin.H{
                "error": err.Error(),
            })
            return
        }

        payment.ID = int(id)

        c.JSON(http.StatusCreated, gin.H{
            "message": "Payment recorded successfully",
            "payment": payment,
        })
    }
}

// Get All Payments
func GetPayments(db *sql.DB) gin.HandlerFunc {
    return func(c *gin.Context) {

        rows, err := db.Query(`
            SELECT id, student_id, amount,
                   payment_date, month, year, note
            FROM payments
            ORDER BY payment_date DESC, id DESC
        `)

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

        id, err := strconv.Atoi(c.Param("id"))

        if err != nil || id <= 0 {
            c.JSON(http.StatusBadRequest, gin.H{
                "error": "Invalid payment ID",
            })
            return
        }

        var p models.Payment

        err = db.QueryRow(`
            SELECT id, student_id, amount,
                   payment_date, month, year, note
            FROM payments
            WHERE id = ?
        `, id).Scan(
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

        studentID, err := strconv.Atoi(c.Param("id"))

        if err != nil || studentID <= 0 {
            c.JSON(http.StatusBadRequest, gin.H{
                "error": "Invalid student ID",
            })
            return
        }

        // Check student exists
        var id int

        err = db.QueryRow(
            "SELECT id FROM students WHERE id = ?",
            studentID,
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
            "payments": payments,
        })
    }
}
