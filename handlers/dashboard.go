
package handlers

import (
    "database/sql"
    "net/http"
    "time"

    "github.com/gin-gonic/gin"
    "tuition-manager/models"
)

func Dashboard(db *sql.DB) gin.HandlerFunc {
    return func(c *gin.Context) {

        // Get current month and year
        now := time.Now()
        month := int(now.Month())
        year := now.Year()

        // Total Students
        var totalStudents int

        err := db.QueryRow(`
            SELECT COUNT(*) FROM students
        `).Scan(&totalStudents)

        if err != nil {
            c.JSON(http.StatusInternalServerError, gin.H{
                "error": err.Error(),
            })
            return
        }

        // Monthly Income
        var monthlyIncome int

        err = db.QueryRow(`
            SELECT COALESCE(SUM(amount), 0)
            FROM payments
            WHERE month = ? AND year = ?
        `, month, year).Scan(&monthlyIncome)

        if err != nil {
            c.JSON(http.StatusInternalServerError, gin.H{
                "error": err.Error(),
            })
            return
        }

        // Paid Students
        var paidStudents int

        err = db.QueryRow(`
            SELECT COUNT(DISTINCT p.student_id)
            FROM payments p
            JOIN students s ON s.id = p.student_id
            WHERE p.month = ?
            AND p.year = ?
            AND s.status = 'active'
        `, month, year).Scan(&paidStudents)

        if err != nil {
            c.JSON(http.StatusInternalServerError, gin.H{
                "error": err.Error(),
            })
            return
        }

        // Total Due for Current Month
        var totalDue int

        err = db.QueryRow(`
            SELECT COALESCE(
                SUM(
                    CASE
                        WHEN s.monthly_fee > COALESCE(p.paid, 0)
                        THEN s.monthly_fee - COALESCE(p.paid, 0)
                        ELSE 0
                    END
                ), 0
            )
            FROM students s
            LEFT JOIN (
                SELECT student_id, SUM(amount) AS paid
                FROM payments
                WHERE month = ? AND year = ?
                GROUP BY student_id
            ) p ON s.id = p.student_id
            WHERE s.status = 'active'
        `, month, year).Scan(&totalDue)

        if err != nil {
            c.JSON(http.StatusInternalServerError, gin.H{
                "error": err.Error(),
            })
            return
        }

        // Get Recent Students
        rows, err := db.Query(`
            SELECT id, name, phone, class, school,
                   subject, monthly_fee, joining_date, status
            FROM students
            ORDER BY id DESC
            LIMIT 5
        `)

        if err != nil {
            c.JSON(http.StatusInternalServerError, gin.H{
                "error": err.Error(),
            })
            return
        }

        recentStudents := []models.Student{}

        for rows.Next() {
            var s models.Student

            err := rows.Scan(
                &s.ID,
                &s.Name,
                &s.Phone,
                &s.Class,
                &s.School,
                &s.Subject,
                &s.MonthlyFee,
                &s.JoiningDate,
                &s.Status,
            )

            if err != nil {
                rows.Close()
                c.JSON(http.StatusInternalServerError, gin.H{
                    "error": err.Error(),
                })
                return
            }

            recentStudents = append(recentStudents, s)
        }

        if err := rows.Err(); err != nil {
            rows.Close()
            c.JSON(http.StatusInternalServerError, gin.H{
                "error": err.Error(),
            })
            return
        }

        rows.Close()

        // Get Recent Payments
        paymentRows, err := db.Query(`
            SELECT id, student_id, amount,
                   payment_date, month, year, note
            FROM payments
            ORDER BY payment_date DESC, id DESC
            LIMIT 5
        `)

        if err != nil {
            c.JSON(http.StatusInternalServerError, gin.H{
                "error": err.Error(),
            })
            return
        }

        recentPayments := []models.Payment{}

        for paymentRows.Next() {
            var p models.Payment

            err := paymentRows.Scan(
                &p.ID,
                &p.StudentID,
                &p.Amount,
                &p.PaymentDate,
                &p.Month,
                &p.Year,
                &p.Note,
            )

            if err != nil {
                paymentRows.Close()
                c.JSON(http.StatusInternalServerError, gin.H{
                    "error": err.Error(),
                })
                return
            }

            recentPayments = append(recentPayments, p)
        }

        if err := paymentRows.Err(); err != nil {
            paymentRows.Close()
            c.JSON(http.StatusInternalServerError, gin.H{
                "error": err.Error(),
            })
            return
        }

        paymentRows.Close()

        // Render Dashboard
        c.HTML(http.StatusOK, "layout", gin.H{
            "Title":          "Dashboard",
            "Page":           "Dashboard",
            "TotalStudents":  totalStudents,
            "MonthlyIncome":  monthlyIncome,
            "PaidStudents":   paidStudents,
            "TotalDue":       totalDue,
            "RecentStudents": recentStudents,
            "RecentPayments": recentPayments,
        })
    }
}
