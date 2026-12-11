package handlers

import (
	"database/sql"
	"encoding/csv"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"tuition-manager/middleware"

	"tuition-manager/models"

	"github.com/gin-gonic/gin"
)

// Normalize phone number for WhatsApp
func normalizeWhatsAppNumber(phone string) string {
	phone = strings.TrimSpace(phone)

	replacer := strings.NewReplacer(
		" ", "",
		"-", "",
		"(", "",
		")", "",
		"+", "",
		".", "",
	)

	phone = replacer.Replace(phone)

	// Convert Bangladesh local number to international format
	if strings.HasPrefix(phone, "01") && len(phone) == 11 {
		phone = "88" + phone
	}

	// Validate Bangladesh mobile number
	if !strings.HasPrefix(phone, "8801") || len(phone) != 13 {
		return ""
	}

	for _, digit := range phone {
		if digit < '0' || digit > '9' {
			return ""
		}
	}

	return phone
}

// Register all website page routes
func PageRoutes(router *gin.Engine, db *sql.DB) {

    // Login page
    router.GET("/login", func(c *gin.Context) {
        renderPage(c, http.StatusOK, gin.H{
            "Title": "Login",
            "Page":  "Login",
        })
    })

	// Teacher Registration Page
router.GET("/register", func(c *gin.Context) {
    renderPage(c, http.StatusOK, gin.H{
        "Title": "Teacher Registration",
        "Page":  "Register",
    })
})

// Forgot Password Page

router.GET("/forgot-password", func(c *gin.Context) {
    renderPage(c, http.StatusOK, gin.H{
        "Title": "Forgot Password",
        "Page":  "ForgotPassword",
    })
})

// Reset Password Page
router.GET("/reset-password", func(c *gin.Context) {
    renderPage(c, http.StatusOK, gin.H{
        "Title": "Reset Password",
        "Page":  "ResetPassword",
    })
})

    // Role-based Dashboard
router.GET("/", middleware.AuthRequired(db), RoleDashboard(db))
router.GET("/dashboard", middleware.AuthRequired(db), RoleDashboard(db))

// User Profile Page
router.GET("/profile",
    middleware.AuthRequired(db),
    func(c *gin.Context) {

        userID, exists := c.Get("user_id")
        if !exists {
            c.String(http.StatusUnauthorized, "Authentication required")
            return
        }

        var profile struct {
            ID        int64
            Name      string
            Email     string
            Phone     string
            Role      string
            Status    string
            CreatedAt string
        }

        err := db.QueryRow(`
            SELECT id, name, email, COALESCE(phone, ''),
                   role, status, created_at
            FROM users
            WHERE id = ?
        `, userID).Scan(
            &profile.ID,
            &profile.Name,
            &profile.Email,
            &profile.Phone,
            &profile.Role,
            &profile.Status,
            &profile.CreatedAt,
        )

        if err == sql.ErrNoRows {
            c.String(http.StatusNotFound, "Profile not found")
            return
        }

        if err != nil {
            c.String(http.StatusInternalServerError, "Failed to load profile")
            return
        }

        renderPage(c, http.StatusOK, gin.H{
            "Title":   "My Profile",
            "Page":    "Profile",
            "Profile": profile,
        })
    },
)

router.GET("/admin/teachers",
    middleware.AuthRequired(db),
    middleware.RequireRole("admin"),
    AdminTeachersPage(db),
)

router.GET("/admin/teachers/:id",
    middleware.AuthRequired(db),
    middleware.RequireRole("admin"),
    AdminTeacherDetails(db),
)
	
	// Students page
	router.GET("/students", middleware.AuthRequired(db), func(c *gin.Context) {
		teacherID, ok := getTeacherID(c)
		if !ok {
			c.JSON(http.StatusUnauthorized, gin.H{
				"error": "Authentication required",
			})
			return
		}

		search := c.Query("search")
		status := c.Query("status")
		classFilter := c.Query("class")

		searchValue := "%" + search + "%"

		query := `
			SELECT id, name, phone, class, school,
			       subject, monthly_fee, joining_date, status
			FROM students
			WHERE user_id = ?
			AND (name LIKE ? OR phone LIKE ?)
		`

		args := []interface{}{teacherID, searchValue, searchValue}

		// Filter by class
		if classFilter != "" {
			query += " AND class = ?"
			args = append(args, classFilter)
		}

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

		// Load available classes for this teacher
		classRows, err := db.Query(`
			SELECT DISTINCT class
			FROM students
			WHERE user_id = ?
			  AND TRIM(class) != ''
			ORDER BY class ASC
		`, teacherID)

		if err != nil {
			c.String(http.StatusInternalServerError, "Failed to load classes")
			return
		}

		classes := []string{}

		for classRows.Next() {
			var class string

			if err := classRows.Scan(&class); err != nil {
				classRows.Close()
				c.String(http.StatusInternalServerError, "Failed to read classes")
				return
			}

			classes = append(classes, class)
		}

		if err := classRows.Err(); err != nil {
			classRows.Close()
			c.String(http.StatusInternalServerError, "Failed to read classes")
			return
		}

		classRows.Close()

		// Student statistics
		var totalStudents, activeStudents, inactiveStudents int

		err = db.QueryRow(`
			SELECT
				COUNT(*),
				COALESCE(SUM(CASE WHEN status = 'active' THEN 1 ELSE 0 END), 0),
				COALESCE(SUM(CASE WHEN status = 'inactive' THEN 1 ELSE 0 END), 0)
			FROM students
			WHERE user_id = ?
		`, teacherID).Scan(
			&totalStudents,
			&activeStudents,
			&inactiveStudents,
		)

		if err != nil {
			c.String(http.StatusInternalServerError, "Failed to load student statistics")
			return
		}

		renderPage(c, http.StatusOK, gin.H{
			"Title":            "Students",
			"Page":             "Students",
			"Students":         students,
			"Search":           search,
			"Status":           status,
			"ClassFilter":      classFilter,
			"Classes":          classes,
			"TotalStudents":    totalStudents,
			"ActiveStudents":   activeStudents,
			"InactiveStudents": inactiveStudents,
		})
	})

	// Add student page
	router.GET("/students/add", middleware.AuthRequired(db), func(c *gin.Context) {
		renderPage(c, http.StatusOK, gin.H{
			"Title": "Add Student",
			"Page":  "Add Student",
		})
	})

	// Edit student page
	router.GET("/students/edit/:id", middleware.AuthRequired(db), func(c *gin.Context) {
		teacherID, ok := getTeacherID(c)
		if !ok {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Authentication required"})
			return
		}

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
        WHERE id = ? AND user_id = ?
    `, id, teacherID).Scan(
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

		renderPage(c, http.StatusOK, gin.H{
			"Title":   "Edit Student",
			"Page":    "Edit Student",
			"Student": student,
		})
	})
	// Student details page
	router.GET("/students/:id", middleware.AuthRequired(db), func(c *gin.Context) {
		teacherID, ok := getTeacherID(c)
		if !ok {
			c.JSON(http.StatusUnauthorized, gin.H{
				"error": "Authentication required",
			})
			return
		}

		id, err := strconv.Atoi(c.Param("id"))
		if err != nil || id <= 0 {
			c.String(http.StatusBadRequest, "Invalid student ID")
			return
		}

		// Get student information
		var student models.Student

		err = db.QueryRow(`
    SELECT id, name, phone, class, school,
           subject, monthly_fee, joining_date, status
    FROM students
    WHERE id = ? AND user_id = ?
`, id, teacherID).Scan(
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

		// Get payment history
		rows, err := db.Query(`
				SELECT id, student_id, amount, payment_date,
				       month, year, note
				FROM payments
				WHERE student_id = ?
				ORDER BY payment_date DESC, id DESC
			`, id)

		if err != nil {
			c.String(http.StatusInternalServerError, "Failed to load payment history")
			return
		}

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
				rows.Close()
				c.String(http.StatusInternalServerError, "Failed to read payments")
				return
			}

			payments = append(payments, payment)
		}

		if err := rows.Err(); err != nil {
			rows.Close()
			c.String(http.StatusInternalServerError, "Failed to read payments")
			return
		}

		rows.Close()

		// Get monthly payment allocations
		type Period struct {
			Month int
			Year  int
		}

		type FeeLedgerEntry struct {
			Month      string
			Year       int
			MonthlyFee int
			PaidAmount int
			DueAmount  int
			Status     string
		}

		allocationRows, err := db.Query(`
				SELECT
					pa.month,
					pa.year,
					SUM(pa.amount)
				FROM payment_allocations pa
				JOIN payments p ON p.id = pa.payment_id
				WHERE p.student_id = ?
				GROUP BY pa.month, pa.year
				ORDER BY pa.year, pa.month
			`, id)

		if err != nil {
			c.String(http.StatusInternalServerError, "Failed to load payment allocations")
			return
		}

		allocations := make(map[Period]int)

		var latestAllocation Period

		for allocationRows.Next() {
			var period Period
			var amount int

			err := allocationRows.Scan(
				&period.Month,
				&period.Year,
				&amount,
			)

			if err != nil {
				allocationRows.Close()
				c.String(http.StatusInternalServerError, "Failed to read payment allocations")
				return
			}

			allocations[period] = amount

			if period.Year > latestAllocation.Year ||
				(period.Year == latestAllocation.Year &&
					period.Month > latestAllocation.Month) {
				latestAllocation = period
			}
		}

		if err := allocationRows.Err(); err != nil {
			allocationRows.Close()
			c.String(http.StatusInternalServerError, "Failed to read payment allocations")
			return
		}

		allocationRows.Close()

		// Calculate current month
		now := time.Now()

		currentPeriod := Period{
			Month: int(now.Month()),
			Year:  now.Year(),
		}

		currentMonthPaid := allocations[currentPeriod]

		currentMonthDue := student.MonthlyFee - currentMonthPaid

		if currentMonthDue < 0 {
			currentMonthDue = 0
		}

		// Calculate future advance balance
		advanceBalance := 0

		for period, amount := range allocations {
			if period.Year > currentPeriod.Year ||
				(period.Year == currentPeriod.Year &&
					period.Month > currentPeriod.Month) {
				advanceBalance += amount
			}
		}

		// Parse student joining date
		joiningDate, err := time.Parse(
			"2006-01-02",
			student.JoiningDate,
		)

		if err != nil {
			c.String(http.StatusInternalServerError, "Invalid student joining date")
			return
		}

		startDate := time.Date(
			joiningDate.Year(),
			joiningDate.Month(),
			1, 0, 0, 0, 0,
			time.Local,
		)

		endDate := time.Date(
			now.Year(),
			now.Month(),
			1, 0, 0, 0, 0,
			time.Local,
		)

		// Include future months with advance allocations
		if latestAllocation.Year > endDate.Year() ||
			(latestAllocation.Year == endDate.Year() &&
				latestAllocation.Month > int(endDate.Month())) {

			endDate = time.Date(
				latestAllocation.Year,
				time.Month(latestAllocation.Month),
				1, 0, 0, 0, 0,
				time.Local,
			)
		}

		if startDate.After(endDate) {
			endDate = startDate
		}

		// Build monthly fee ledger
		feeLedger := []FeeLedgerEntry{}

		totalOutstandingDue := 0

		for date := startDate; !date.After(endDate); date = date.AddDate(0, 1, 0) {

			period := Period{
				Month: int(date.Month()),
				Year:  date.Year(),
			}

			paid := allocations[period]
			due := student.MonthlyFee - paid

			if due < 0 {
				due = 0
			}
			// Count dues only up to the current month.
			// Future months should not be counted as outstanding dues.
			if date.Year() < now.Year() ||
				(date.Year() == now.Year() &&
					date.Month() <= now.Month()) {

				totalOutstandingDue += due
			}

			status := "Unpaid"

			if due == 0 {
				status = "Paid"
			} else if paid > 0 {
				status = "Partial"
			}

			feeLedger = append(feeLedger, FeeLedgerEntry{
				Month:      date.Month().String(),
				Year:       date.Year(),
				MonthlyFee: student.MonthlyFee,
				PaidAmount: paid,
				DueAmount:  due,
				Status:     status,
			})
		}

		// Render student details
		renderPage(c, http.StatusOK, gin.H{
			"Title":               "Student Details",
			"Page":                "Student Details",
			"Student":             student,
			"Payments":            payments,
			"TotalPayments":       totalPayments,
			"TotalPaid":           totalPaid,
			"CurrentMonthDue":     currentMonthDue,
			"AdvanceBalance":      advanceBalance,
			"TotalOutstandingDue": totalOutstandingDue,
			"FeeLedger":           feeLedger,
		})
	})


	// Export Monthly Dues as CSV
	router.GET("/dues/export", middleware.AuthRequired(db), func(c *gin.Context) {
		teacherID, ok := getTeacherID(c)
		if !ok {
			c.JSON(http.StatusUnauthorized, gin.H{
				"error": "Authentication required",
			})
			return
		}

		now := time.Now()

		month := int(now.Month())
		year := now.Year()

		// Get selected month
		if monthParam := c.Query("month"); monthParam != "" {
			selectedMonth, err := strconv.Atoi(monthParam)

			if err != nil || selectedMonth < 1 || selectedMonth > 12 {
				c.String(http.StatusBadRequest, "Invalid month")
				return
			}

			month = selectedMonth
		}

		// Get selected year
		if yearParam := c.Query("year"); yearParam != "" {
			selectedYear, err := strconv.Atoi(yearParam)

			if err != nil || selectedYear < 2000 || selectedYear > 2100 {
				c.String(http.StatusBadRequest, "Invalid year")
				return
			}

			year = selectedYear
		}

		// Get payment status
		statusFilter := c.Query("status")

		if statusFilter != "Paid" &&
			statusFilter != "Partial" &&
			statusFilter != "Unpaid" {
			statusFilter = "All"
		}

		// Load only this teacher's students and payment allocations
		rows, err := db.Query(`
			SELECT
				s.id,
				s.name,
				s.phone,
				s.class,
				s.monthly_fee,
				COALESCE(monthly_paid.paid_amount, 0)
			FROM students s
			LEFT JOIN (
				SELECT
					p.student_id,
					pa.month,
					pa.year,
					SUM(pa.amount) AS paid_amount
				FROM payment_allocations pa
				JOIN payments p ON p.id = pa.payment_id
				JOIN students ps ON ps.id = p.student_id
				WHERE pa.month = ?
				  AND pa.year = ?
				  AND ps.user_id = ?
				GROUP BY p.student_id, pa.month, pa.year
			) monthly_paid
				ON monthly_paid.student_id = s.id
			WHERE s.status = 'active'
			  AND s.user_id = ?
			ORDER BY s.name ASC
		`, month, year, teacherID, teacherID)

		if err != nil {
			c.String(http.StatusInternalServerError, "Failed to load dues")
			return
		}
		defer rows.Close()

		// Prepare CSV response
		filename := "monthly_dues_" +
			strconv.Itoa(year) + "_" +
			strconv.Itoa(month) + ".csv"

		c.Header("Content-Type", "text/csv; charset=utf-8")
		c.Header("Content-Disposition", "attachment; filename="+filename)

		// UTF-8 BOM for Excel compatibility
		c.Writer.Write([]byte{0xEF, 0xBB, 0xBF})

		writer := csv.NewWriter(c.Writer)
		defer writer.Flush()

		// CSV Header
		err = writer.Write([]string{
			"Student ID",
			"Student Name",
			"Phone",
			"Class",
			"Monthly Fee",
			"Paid Amount",
			"Due Amount",
			"Payment Status",
		})

		if err != nil {
			return
		}

		for rows.Next() {
			var id int
			var name, phone, class string
			var monthlyFee, paidAmount int

			err := rows.Scan(
				&id,
				&name,
				&phone,
				&class,
				&monthlyFee,
				&paidAmount,
			)

			if err != nil {
				return
			}

			dueAmount := monthlyFee - paidAmount

			if dueAmount < 0 {
				dueAmount = 0
			}

			status := "Unpaid"

			if dueAmount == 0 {
				status = "Paid"
			} else if paidAmount > 0 {
				status = "Partial"
			}

			// Apply status filter
			if statusFilter != "All" && status != statusFilter {
				continue
			}

			record := []string{
				strconv.Itoa(id),
				name,
				phone,
				class,
				strconv.Itoa(monthlyFee),
				strconv.Itoa(paidAmount),
				strconv.Itoa(dueAmount),
				status,
			}

			if err := writer.Write(record); err != nil {
				return
			}
		}

		if err := rows.Err(); err != nil {
			return
		}
	})



	// Monthly Due Management page
	router.GET("/dues", middleware.AuthRequired(db), func(c *gin.Context) {
		teacherID, ok := getTeacherID(c)
		if !ok {
			c.JSON(http.StatusUnauthorized, gin.H{
				"error": "Authentication required",
			})
			return
		}

		now := time.Now()

		month := int(now.Month())
		year := now.Year()

		// Get selected month
		if monthParam := c.Query("month"); monthParam != "" {
			selectedMonth, err := strconv.Atoi(monthParam)

			if err != nil || selectedMonth < 1 || selectedMonth > 12 {
				c.String(http.StatusBadRequest, "Invalid month")
				return
			}

			month = selectedMonth
		}

		// Get selected year
		if yearParam := c.Query("year"); yearParam != "" {
			selectedYear, err := strconv.Atoi(yearParam)

			if err != nil || selectedYear < 2000 || selectedYear > 2100 {
				c.String(http.StatusBadRequest, "Invalid year")
				return
			}

			year = selectedYear
		}

		rows, err := db.Query(`
			SELECT
				s.id,
				s.name,
				s.phone,
				s.class,
				s.monthly_fee,
				COALESCE(monthly_paid.paid_amount, 0) AS paid_amount
			FROM students s
			LEFT JOIN (
				SELECT
					p.student_id,
					pa.month,
					pa.year,
					SUM(pa.amount) AS paid_amount
				FROM payment_allocations pa
				JOIN payments p ON p.id = pa.payment_id
				JOIN students ps ON ps.id = p.student_id
				WHERE pa.month = ?
				  AND pa.year = ?
				  AND ps.user_id = ?
				GROUP BY p.student_id, pa.month, pa.year
			) monthly_paid
				ON monthly_paid.student_id = s.id
			WHERE s.status = 'active'
			  AND s.user_id = ?
			ORDER BY s.name ASC
		`, month, year, teacherID, teacherID)

		if err != nil {
			c.String(http.StatusInternalServerError, "Failed to load monthly dues")
			return
		}

		defer rows.Close()

		type DueStudent struct {
			ID              int
			Name            string
			Phone           string
			Class           string
			MonthlyFee      int
			PaidAmount      int
			DueAmount       int
			Status          string
			ReminderMessage string
			WhatsAppURL     string
		}

		statusFilter := c.Query("status")

		if statusFilter != "Paid" &&
			statusFilter != "Partial" &&
			statusFilter != "Unpaid" &&
			statusFilter != "Reminder" {
			statusFilter = "All"
		}

		students := []DueStudent{}

		var totalFee, totalPaid, totalDue int

		var unpaidCount, partialCount, paidCount, totalReminderCount int

		for rows.Next() {
			var student DueStudent

			err := rows.Scan(
				&student.ID,
				&student.Name,
				&student.Phone,
				&student.Class,
				&student.MonthlyFee,
				&student.PaidAmount,
			)

			if err != nil {
				c.String(http.StatusInternalServerError, "Failed to read due records")
				return
			}

			student.DueAmount = student.MonthlyFee - student.PaidAmount

			if student.DueAmount < 0 {
				student.DueAmount = 0
			}

			if student.DueAmount == 0 {
				student.Status = "Paid"
			} else if student.PaidAmount > 0 {
				student.Status = "Partial"
			} else {
				student.Status = "Unpaid"
			}

			switch student.Status {
			case "Unpaid":
				unpaidCount++
				totalReminderCount++

			case "Partial":
				partialCount++
				totalReminderCount++

			case "Paid":
				paidCount++
			}

			if statusFilter == "Reminder" {
				if student.Status == "Paid" {
					continue
				}
			} else if statusFilter != "All" && student.Status != statusFilter {
				continue
			}

			// Generate payment reminder message
			if student.DueAmount > 0 {
				student.ReminderMessage = "Assalamu Alaikum " + student.Name +
					", your tuition fee of Tk " +
					strconv.Itoa(student.DueAmount) +
					" for " + time.Month(month).String() +
					" " + strconv.Itoa(year) +
					" is due. Please pay soon. Thank you."
			}

			// Generate WhatsApp URL
			whatsappNumber := strings.NewReplacer(
				" ", "",
				"-", "",
				"(", "",
				")", "",
				"+", "",
				".", "",
			).Replace(strings.TrimSpace(student.Phone))

			if student.DueAmount > 0 && whatsappNumber != "" {
				student.WhatsAppURL = "https://wa.me/" +
					whatsappNumber +
					"?text=" + url.QueryEscape(student.ReminderMessage)
			}

			totalFee += student.MonthlyFee
			totalPaid += student.PaidAmount
			totalDue += student.DueAmount

			students = append(students, student)
		}

		if err := rows.Err(); err != nil {
			c.String(http.StatusInternalServerError, "Failed to process due records")
			return
		}

		// Get total payment records belonging to this teacher
		var totalPayments int

		err = db.QueryRow(`
			SELECT COUNT(*)
			FROM payments p
			JOIN students s ON p.student_id = s.id
			WHERE s.user_id = ?
		`, teacherID).Scan(&totalPayments)

		if err != nil {
			c.String(http.StatusInternalServerError, "Failed to load payment count")
			return
		}

		totalStudents := totalReminderCount + paidCount

		renderPage(c, http.StatusOK, gin.H{
			"Title":              "Monthly Dues",
			"Page":               "Monthly Dues",
			"Month":              time.Month(month).String(),
			"Year":               year,
			"SelectedMonth":      month,
			"SelectedYear":       year,
			"Years":              []int{2025, 2026, 2027, 2028, 2029, 2030},
			"Students":           students,
			"TotalFee":           totalFee,
			"TotalPaid":          totalPaid,
			"TotalDue":           totalDue,
			"StatusFilter":       statusFilter,
			"UnpaidCount":        unpaidCount,
			"PartialCount":       partialCount,
			"PaidCount":          paidCount,
			"TotalReminderCount": totalReminderCount,
			"TotalPayments":      totalPayments,
			"TotalStudents":      totalStudents,
		})
	})

	// Payment Receipt page
	router.GET("/payments/:id/receipt",
    middleware.AuthRequired(db),
    middleware.RequireRole("teacher"),
    func(c *gin.Context) {
		id, err := strconv.Atoi(c.Param("id"))
		if err != nil || id <= 0 {
			c.String(http.StatusBadRequest, "Invalid payment ID")
			return
		}
		teacherID, exists := c.Get("user_id")
if !exists {
    c.String(http.StatusUnauthorized, "Authentication required")
    return
}

		var payment models.Payment
		var studentName, studentPhone string

		err = db.QueryRow(`
			SELECT
				p.id,
				p.student_id,
				p.amount,
				p.payment_date,
				p.month,
				p.year,
				p.note,
				s.name,
				s.phone
			FROM payments p
			JOIN students s ON s.id = p.student_id
			WHERE p.id = ? AND s.user_id = ?
		`, id, teacherID).Scan(
			&payment.ID,
			&payment.StudentID,
			&payment.Amount,
			&payment.PaymentDate,
			&payment.Month,
			&payment.Year,
			&payment.Note,
			&studentName,
			&studentPhone,
		)

		if err == sql.ErrNoRows {
			c.String(http.StatusNotFound, "Payment not found")
			return
		}

		if err != nil {
			c.String(http.StatusInternalServerError, "Failed to load payment receipt")
			return
		}

		renderPage(c, http.StatusOK, gin.H{
			"Title":        "Payment Receipt",
			"Page":         "Payment Receipt",
			"Payment":      payment,
			"StudentName":  studentName,
			"StudentPhone": studentPhone,
		})
	})

	
// Reports & Analytics page
router.GET("/reports",
    middleware.AuthRequired(db),
    func(c *gin.Context) {

        type MonthlyReport struct {
            Month        string
            Year         int
            Total        int
            PaymentCount int
        }

        userRole, exists := c.Get("user_role")
        if !exists {
            c.String(http.StatusUnauthorized, "Authentication required")
            return
        }

        role, ok := userRole.(string)
        if !ok || (role != "admin" && role != "teacher") {
            c.String(http.StatusForbidden, "Access denied")
            return
        }

        userID, _ := c.Get("user_id")

        var totalCollection int
        var totalPayments int
        var activeStudents int

        // All-time collection and payment count
        paymentQuery := `
            SELECT
                COALESCE(SUM(p.amount), 0),
                COUNT(*)
            FROM payments p
            JOIN students s ON s.id = p.student_id
        `

        paymentArgs := []interface{}{}

        if role == "teacher" {
            paymentQuery += ` WHERE s.user_id = ?`
            paymentArgs = append(paymentArgs, userID)
        }

        err := db.QueryRow(paymentQuery, paymentArgs...).Scan(
            &totalCollection,
            &totalPayments,
        )

        if err != nil {
            c.String(http.StatusInternalServerError, "Failed to load payment reports")
            return
        }

        // Active student count
        studentQuery := `
            SELECT COUNT(*)
            FROM students
            WHERE status = 'active'
        `

        studentArgs := []interface{}{}

        if role == "teacher" {
            studentQuery += ` AND user_id = ?`
            studentArgs = append(studentArgs, userID)
        }

        err = db.QueryRow(studentQuery, studentArgs...).Scan(&activeStudents)

        if err != nil {
            c.String(http.StatusInternalServerError, "Failed to load student reports")
            return
        }

        // Last 6 months collection report
        now := time.Now()
        monthlyReports := []MonthlyReport{}

        for i := 5; i >= 0; i-- {
            reportDate := time.Date(
                now.Year(),
                now.Month()-time.Month(i),
                1, 0, 0, 0, 0, now.Location(),
            )

            month := int(reportDate.Month())
            year := reportDate.Year()

            var total int
            var count int

            monthlyQuery := `
                SELECT
                    COALESCE(SUM(p.amount), 0),
                    COUNT(*)
                FROM payments p
                JOIN students s ON s.id = p.student_id
                WHERE p.month = ? AND p.year = ?
            `

            monthlyArgs := []interface{}{month, year}

            if role == "teacher" {
                monthlyQuery += ` AND s.user_id = ?`
                monthlyArgs = append(monthlyArgs, userID)
            }

            err := db.QueryRow(monthlyQuery, monthlyArgs...).Scan(&total, &count)

            if err != nil {
                c.String(http.StatusInternalServerError, "Failed to load monthly reports")
                return
            }

            monthlyReports = append(monthlyReports, MonthlyReport{
                Month:        reportDate.Month().String(),
                Year:         year,
                Total:        total,
                PaymentCount: count,
            })
        }

        renderPage(c, http.StatusOK, gin.H{
            "Title":           "Reports & Analytics",
            "Page":            "Reports",
            "TotalCollection": totalCollection,
            "TotalPayments":   totalPayments,
            "ActiveStudents":  activeStudents,
            "MonthlyReports":  monthlyReports,
        })
    })

	// Database Backup
	router.GET("/backup",
    middleware.AuthRequired(db),
    middleware.RequireRole("admin"),
    func(c *gin.Context) {

		// Create backup directory
		backupDir := "backups"

		err := os.MkdirAll(backupDir, 0755)
		if err != nil {
			c.String(http.StatusInternalServerError, "Failed to create backup directory")
			return
		}

		// Generate backup filename
		filename := "tuition_backup_" + time.Now().Format("20060102_150405") + ".db"

		backupPath := filepath.Join(backupDir, filename)

		// Create SQLite database snapshot
		_, err = db.Exec("VACUUM INTO ?", backupPath)
		if err != nil {
			c.String(http.StatusInternalServerError, "Failed to create database backup")
			return
		}

		// Download backup file
		c.FileAttachment(backupPath, filename)
	})

	
	// Payments page
	router.GET("/payments", middleware.AuthRequired(db), func(c *gin.Context) {
		teacherID, ok := getTeacherID(c)
		if !ok {
			c.JSON(http.StatusUnauthorized, gin.H{
				"error": "Authentication required",
			})
			return
		}

		currentTime := time.Now()
		currentMonth := int(currentTime.Month())
		currentYear := currentTime.Year()

		// Load payments belonging to this teacher
		rows, err := db.Query(`
			SELECT
				p.id, p.student_id, p.amount, p.payment_date,
				p.month, p.year, p.note,
				s.name
			FROM payments p
			JOIN students s ON p.student_id = s.id
			WHERE s.user_id = ?
			ORDER BY p.id DESC
		`, teacherID)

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

		// Payment statistics for this teacher
		err = db.QueryRow(`
			SELECT COUNT(*), COALESCE(SUM(p.amount), 0)
			FROM payments p
			JOIN students s ON p.student_id = s.id
			WHERE s.user_id = ?
		`, teacherID).Scan(&totalPayments, &totalCollection)

		if err != nil {
			c.String(http.StatusInternalServerError, "Failed to load payment statistics")
			return
		}

		// Current month's collection for this teacher
		err = db.QueryRow(`
			SELECT COALESCE(SUM(p.amount), 0)
			FROM payments p
			JOIN students s ON p.student_id = s.id
			WHERE p.month = ?
			  AND p.year = ?
			  AND s.user_id = ?
		`, currentMonth, currentYear, teacherID).Scan(&monthlyCollection)

		if err != nil {
			c.String(http.StatusInternalServerError, "Failed to load monthly collection")
			return
		}

		// Load only this teacher's students for the payment form
		studentRows, err := db.Query(`
			SELECT id, name, phone, class, school,
			       subject, monthly_fee, joining_date, status
			FROM students
			WHERE user_id = ?
			ORDER BY name
		`, teacherID)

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

		renderPage(c, http.StatusOK, gin.H{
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