
package handlers

import (
	"database/sql"
	"net/http"
	"strconv"
	"time"

	"tuition-manager/models"

	"github.com/gin-gonic/gin"
)

// Register all website page routes
func PageRoutes(router *gin.Engine, db *sql.DB) {

	// Dashboard page
	router.GET("/", Dashboard(db))

		// Students page
	router.GET("/students", func(c *gin.Context) {
		search := c.Query("search")
		status := c.Query("status")

		searchValue := "%" + search + "%"

		query := `
			SELECT id, name, phone, class, school,
			       subject, monthly_fee, joining_date, status
			FROM students
			WHERE (name LIKE ? OR phone LIKE ?)
		`

		args := []interface{}{searchValue, searchValue}

		// Filter by student status
		if status == "active" || status == "inactive" {
			query += " AND status = ?"
			args = append(args, status)
		}

		query += " ORDER BY id DESC"

		rows, err := db.Query(query, args...)
		if err != nil {
			c.String(http.StatusInternalServerError, "Failed to load students")
			return
		}

		
		defer rows.Close()

		students := []models.Student{}

		for rows.Next() {
			var student models.Student

			err := rows.Scan(
				&student.ID,
				&student.Name,
				&student.Phone,
				&student.Class,
				&student.School,
				&student.Subject,
				&student.MonthlyFee,
				&student.JoiningDate,
				&student.Status,
			)

			if err != nil {
				c.String(http.StatusInternalServerError, "Failed to read students")
				return
			}

			students = append(students, student)
		}

		if err := rows.Err(); err != nil {
			c.String(http.StatusInternalServerError, "Failed to read students")
			return
		}

		var totalStudents, activeStudents, inactiveStudents int

		err = db.QueryRow(`
			SELECT
				COUNT(*),
				COALESCE(SUM(CASE WHEN status = 'active' THEN 1 ELSE 0 END), 0),
				COALESCE(SUM(CASE WHEN status = 'inactive' THEN 1 ELSE 0 END), 0)
			FROM students
		`).Scan(
			&totalStudents,
			&activeStudents,
			&inactiveStudents,
		)

		if err != nil {
			c.String(http.StatusInternalServerError, "Failed to load student statistics")
			return
		}

		c.HTML(http.StatusOK, "layout", gin.H{
   		"Title":            "Students",
   		"Page":             "Students",
  		"Students":         students,
  		"Search":           search,
  		"Status":           status,
    	"TotalStudents":    totalStudents,
    	"ActiveStudents":   activeStudents,
    	"InactiveStudents": inactiveStudents,
})

	})

	// Add student page
	router.GET("/students/add", func(c *gin.Context) {
		c.HTML(http.StatusOK, "layout", gin.H{
			"Title": "Add Student",
			"Page":  "Add Student",
		})
	})

	// Edit student page
	router.GET("/students/edit/:id", func(c *gin.Context) {
		id, err := strconv.Atoi(c.Param("id"))

		if err != nil || id <= 0 {
			c.String(http.StatusBadRequest, "Invalid student ID")
			return
		}

		var student models.Student

		err = db.QueryRow(`
			SELECT id, name, phone, class, school,
			       subject, monthly_fee, joining_date, status
			FROM students
			WHERE id = ?
		`, id).Scan(
			&student.ID,
			&student.Name,
			&student.Phone,
			&student.Class,
			&student.School,
			&student.Subject,
			&student.MonthlyFee,
			&student.JoiningDate,
			&student.Status,
		)

		if err == sql.ErrNoRows {
			c.String(http.StatusNotFound, "Student not found")
			return
		}

		if err != nil {
			c.String(http.StatusInternalServerError, "Failed to load student")
			return
		}

		c.HTML(http.StatusOK, "layout", gin.H{
			"Title":   "Edit Student",
			"Page":    "Edit Student",
			"Student": student,
		})
	})


	// Student details page
	router.GET("/students/:id", func(c *gin.Context) {
		id, err := strconv.Atoi(c.Param("id"))
		if err != nil || id <= 0 {
			c.String(http.StatusBadRequest, "Invalid student ID")
			return
		}
		    // Get payment summary
    var totalPayments int
    var totalPaid int

    err = db.QueryRow(`
        SELECT COUNT(*), COALESCE(SUM(amount), 0)
        FROM payments
        WHERE student_id = ?
    `, id).Scan(&totalPayments, &totalPaid)

    if err != nil {
        c.String(http.StatusInternalServerError, "Failed to load payment summary")
        return
    }

		// Get student information
		var student models.Student

		err = db.QueryRow(`
			SELECT id, name, phone, class, school,
			       subject, monthly_fee, joining_date, status
			FROM students
			WHERE id = ?
		`, id).Scan(
			&student.ID,
			&student.Name,
			&student.Phone,
			&student.Class,
			&student.School,
			&student.Subject,
			&student.MonthlyFee,
			&student.JoiningDate,
			&student.Status,
		)

		if err == sql.ErrNoRows {
			c.String(http.StatusNotFound, "Student not found")
			return
		}

		if err != nil {
			c.String(http.StatusInternalServerError, "Failed to load student")
			return
		}

		// Get student's payment history
		rows, err := db.Query(`
			SELECT id, student_id, amount, payment_date,
			       month, year, note
			FROM payments
			WHERE student_id = ?
			ORDER BY year DESC, month DESC, id DESC
		`, id)

		if err != nil {
			c.String(http.StatusInternalServerError, "Failed to load payment history")
			return
		}
		defer rows.Close()

		payments := []models.Payment{}

		for rows.Next() {
			var payment models.Payment

			err := rows.Scan(
				&payment.ID,
				&payment.StudentID,
				&payment.Amount,
				&payment.PaymentDate,
				&payment.Month,
				&payment.Year,
				&payment.Note,
			)

			if err != nil {
				c.String(http.StatusInternalServerError, "Failed to read payments")
				return
			}

			payments = append(payments, payment)
		}

		if err := rows.Err(); err != nil {
            c.String(http.StatusInternalServerError, "Failed to read payments")
            return
        }

        // Calculate current month due
        currentTime := time.Now()
        currentMonth := int(currentTime.Month())
        currentYear := currentTime.Year()

        var currentMonthPaid int

        err = db.QueryRow(`
            SELECT COALESCE(SUM(amount), 0)
            FROM payments
            WHERE student_id = ?
            AND month = ?
            AND year = ?
        `, id, currentMonth, currentYear).Scan(&currentMonthPaid)

        if err != nil {
            c.String(http.StatusInternalServerError, "Failed to calculate current month payment")
            return
        }

        currentMonthDue := student.MonthlyFee - currentMonthPaid

        if currentMonthDue < 0 {
            currentMonthDue = 0
        }

        c.HTML(http.StatusOK, "layout", gin.H{
            "Title":           "Student Details",
            "Page":            "Student Details",
            "Student":         student,
            "Payments":        payments,
            "TotalPayments":   totalPayments,
            "TotalPaid":       totalPaid,
            "CurrentMonthDue": currentMonthDue,
        })
	})

	// Payments page
	router.GET("/payments", func(c *gin.Context) {
		currentTime := time.Now()
		currentMonth := int(currentTime.Month())
		currentYear := currentTime.Year()

		rows, err := db.Query(`
			SELECT
				p.id, p.student_id, p.amount, p.payment_date,
				p.month, p.year, p.note,
				COALESCE(s.name, 'Unknown')
			FROM payments p
			LEFT JOIN students s ON p.student_id = s.id
			ORDER BY p.id DESC
		`)

		if err != nil {
			c.String(http.StatusInternalServerError, "Failed to load payments")
			return
		}
		defer rows.Close()

		type PaymentRow struct {
			models.Payment
			StudentName string
		}

		payments := []PaymentRow{}

		for rows.Next() {
			var payment PaymentRow

			err := rows.Scan(
				&payment.ID,
				&payment.StudentID,
				&payment.Amount,
				&payment.PaymentDate,
				&payment.Month,
				&payment.Year,
				&payment.Note,
				&payment.StudentName,
			)

			if err != nil {
				c.String(http.StatusInternalServerError, "Failed to read payments")
				return
			}

			payments = append(payments, payment)
		}

		if err := rows.Err(); err != nil {
			c.String(http.StatusInternalServerError, "Failed to read payments")
			return
		}

		var totalPayments int
		var totalCollection, monthlyCollection int

		err = db.QueryRow(`
			SELECT COUNT(*), COALESCE(SUM(amount), 0)
			FROM payments
		`).Scan(&totalPayments, &totalCollection)

		if err != nil {
			c.String(http.StatusInternalServerError, "Failed to load payment statistics")
			return
		}

		err = db.QueryRow(`
			SELECT COALESCE(SUM(amount), 0)
			FROM payments
			WHERE month = ? AND year = ?
		`, currentMonth, currentYear).Scan(&monthlyCollection)

		if err != nil {
			c.String(http.StatusInternalServerError, "Failed to load monthly collection")
			return
		}

		// Load students for the payment form
		studentRows, err := db.Query(`
			SELECT id, name, phone, class, school,
			       subject, monthly_fee, joining_date, status
			FROM students
			ORDER BY name
		`)

		if err != nil {
			c.String(http.StatusInternalServerError, "Failed to load students")
			return
		}
		defer studentRows.Close()

		students := []models.Student{}

		for studentRows.Next() {
			var student models.Student

			err := studentRows.Scan(
				&student.ID,
				&student.Name,
				&student.Phone,
				&student.Class,
				&student.School,
				&student.Subject,
				&student.MonthlyFee,
				&student.JoiningDate,
				&student.Status,
			)

			if err != nil {
				c.String(http.StatusInternalServerError, "Failed to read students")
				return
			}

			students = append(students, student)
		}

		if err := studentRows.Err(); err != nil {
			c.String(http.StatusInternalServerError, "Failed to read students")
			return
		}

		c.HTML(http.StatusOK, "layout", gin.H{
			"Title":             "Payments",
			"Page":              "Payments",
			"Payments":          payments,
			"Students":          students,
			"TotalPayments":     totalPayments,
			"TotalCollection":   totalCollection,
			"MonthlyCollection": monthlyCollection,
		})
	})
}
