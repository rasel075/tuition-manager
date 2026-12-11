
package handlers

import (
	"database/sql"
	"net/http"
	"errors"
	"net/mail"
	"strconv"
	"strings"
	"golang.org/x/crypto/bcrypt"
	"tuition-manager/services"

	"github.com/gin-gonic/gin"
)

type RecentTeacher struct {
	ID        int64
	Name      string
	Email     string
	Status    string
	CreatedAt string
}

func AdminDashboard(db *sql.DB) gin.HandlerFunc {
	return func(c *gin.Context) {

		var totalTeachers int
		var activeTeachers int
		var totalStudents int
		var totalCollection int

		// Total Teachers
		err := db.QueryRow(`
			SELECT COUNT(*)
			FROM users
			WHERE role = 'teacher'
		`).Scan(&totalTeachers)

		if err != nil {
			c.String(http.StatusInternalServerError, "Failed to load teachers")
			return
		}

		// Active Teachers
		err = db.QueryRow(`
			SELECT COUNT(*)
			FROM users
			WHERE role = 'teacher'
			AND status = 'active'
		`).Scan(&activeTeachers)

		if err != nil {
			c.String(http.StatusInternalServerError, "Failed to load active teachers")
			return
		}

		// Total Students
		err = db.QueryRow(`
			SELECT COUNT(*)
			FROM students
		`).Scan(&totalStudents)

		if err != nil {
			c.String(http.StatusInternalServerError, "Failed to load students")
			return
		}

		// Total Collection
		err = db.QueryRow(`
			SELECT COALESCE(SUM(amount), 0)
			FROM payments
		`).Scan(&totalCollection)

		if err != nil {
			c.String(http.StatusInternalServerError, "Failed to load collection")
			return
		}

		// Recent Teachers
		rows, err := db.Query(`
			SELECT id, name, email, status, created_at
			FROM users
			WHERE role = 'teacher'
			ORDER BY id DESC
			LIMIT 5
		`)

		if err != nil {
			c.String(http.StatusInternalServerError, "Failed to load recent teachers")
			return
		}
		defer rows.Close()

		recentTeachers := []RecentTeacher{}

		for rows.Next() {
			var teacher RecentTeacher

			err := rows.Scan(
				&teacher.ID,
				&teacher.Name,
				&teacher.Email,
				&teacher.Status,
				&teacher.CreatedAt,
			)

			if err != nil {
				c.String(http.StatusInternalServerError, "Failed to read teachers")
				return
			}

			recentTeachers = append(recentTeachers, teacher)
		}

		if err := rows.Err(); err != nil {
			c.String(http.StatusInternalServerError, "Failed to read teachers")
			return
		}

		renderPage(c, http.StatusOK, gin.H{
    "Title":           "Admin Dashboard",
    "Page":            "Admin Dashboard",
    "TotalTeachers":   totalTeachers,
    "ActiveTeachers":  activeTeachers,
    "TotalStudents":   totalStudents,
    "TotalCollection": totalCollection,
    "RecentTeachers":  recentTeachers,
})
	}
}

func RoleDashboard(db *sql.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		userRole, exists := c.Get("user_role")

		if !exists {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{
				"error": "Authentication required",
			})
			return
		}

		role, ok := userRole.(string)
		if !ok {
			c.AbortWithStatusJSON(http.StatusForbidden, gin.H{
				"error": "Invalid user role",
			})
			return
		}

		switch role {
		case "admin":
			AdminDashboard(db)(c)

		case "teacher":
			Dashboard(db)(c)

		default:
			c.AbortWithStatusJSON(http.StatusForbidden, gin.H{
				"error": "You do not have permission",
			})
		}
	}
}


func AdminTeachersPage(db *sql.DB) gin.HandlerFunc {
    return func(c *gin.Context) {

        rows, err := db.Query(`
            SELECT id, name, email, phone, status, created_at
            FROM users
            WHERE role = 'teacher'
            ORDER BY id DESC
        `)

        if err != nil {
            c.String(http.StatusInternalServerError, "Failed to load teachers")
            return
        }
        defer rows.Close()

        type Teacher struct {
            ID        int64
            Name      string
            Email     string
            Phone     string
            Status    string
            CreatedAt string
        }

        teachers := []Teacher{}

        for rows.Next() {
            var teacher Teacher

            err := rows.Scan(
                &teacher.ID,
                &teacher.Name,
                &teacher.Email,
                &teacher.Phone,
                &teacher.Status,
                &teacher.CreatedAt,
            )

            if err != nil {
                c.String(http.StatusInternalServerError, "Failed to read teachers")
                return
            }

            teachers = append(teachers, teacher)
        }

        if err := rows.Err(); err != nil {
            c.String(http.StatusInternalServerError, "Failed to read teachers")
            return
        }

        renderPage(c, http.StatusOK, gin.H{
            "Title":    "Manage Teachers",
            "Page":     "Manage Teachers",
            "Teachers": teachers,
        })
    }
}

func AdminTeacherDetails(db *sql.DB) gin.HandlerFunc {
    return func(c *gin.Context) {

        teacherID := c.Param("id")

        var teacher struct {
            ID        int64
            Name      string
            Email     string
            Phone     string
            Status    string
            CreatedAt string
        }

        err := db.QueryRow(`
            SELECT id, name, email, COALESCE(phone, ''),
                   status, created_at
            FROM users
            WHERE id = ? AND role = 'teacher'
        `, teacherID).Scan(
            &teacher.ID,
            &teacher.Name,
            &teacher.Email,
            &teacher.Phone,
            &teacher.Status,
            &teacher.CreatedAt,
        )

        if err == sql.ErrNoRows {
            c.String(http.StatusNotFound, "Teacher not found")
            return
        }

        if err != nil {
            c.String(http.StatusInternalServerError, "Failed to load teacher")
            return
        }

        // Student structure
        type TeacherStudent struct {
            ID         int64
            Name       string
            Phone      string
            Class      string
            Subject    string
            MonthlyFee int
            Status     string
        }

        // Load teacher's students
        rows, err := db.Query(`
            SELECT
                id,
                name,
                COALESCE(phone, ''),
                COALESCE(class, ''),
                COALESCE(subject, ''),
                COALESCE(monthly_fee, 0),
                status
            FROM students
            WHERE user_id = ?
            ORDER BY id DESC
        `, teacher.ID)

        if err != nil {
            c.String(http.StatusInternalServerError, "Failed to load students")
            return
        }
        defer rows.Close()

        students := []TeacherStudent{}

        for rows.Next() {
            var student TeacherStudent

            err := rows.Scan(
                &student.ID,
                &student.Name,
                &student.Phone,
                &student.Class,
                &student.Subject,
                &student.MonthlyFee,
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

        var totalStudents int
        var activeStudents int
        var totalCollection int
        var totalPayments int

        err = db.QueryRow(`
            SELECT COUNT(*),
                   COALESCE(SUM(CASE WHEN status = 'active' THEN 1 ELSE 0 END), 0)
            FROM students
            WHERE user_id = ?
        `, teacher.ID).Scan(&totalStudents, &activeStudents)

        if err != nil {
            c.String(http.StatusInternalServerError, "Failed to load student statistics")
            return
        }

        err = db.QueryRow(`
            SELECT COALESCE(SUM(p.amount), 0), COUNT(*)
            FROM payments p
            JOIN students s ON s.id = p.student_id
            WHERE s.user_id = ?
        `, teacher.ID).Scan(&totalCollection, &totalPayments)

        if err != nil {
            c.String(http.StatusInternalServerError, "Failed to load payments")
            return
        }

        renderPage(c, http.StatusOK, gin.H{
            "Title":           "Teacher Details",
            "Page":            "Teacher Details",
            "Teacher":         teacher,
            "Students":        students,
            "TotalStudents":   totalStudents,
            "ActiveStudents":  activeStudents,
            "TotalCollection": totalCollection,
            "TotalPayments":   totalPayments,
        })
    }
}

func AdminCreateTeacher(db *sql.DB) gin.HandlerFunc {
    return func(c *gin.Context) {

        var req struct {
            Name     string `json:"name"`
            Email    string `json:"email"`
            Phone    string `json:"phone"`
            Password string `json:"password"`
        }

        if err := c.ShouldBindJSON(&req); err != nil {
            c.JSON(http.StatusBadRequest, gin.H{
                "error": "Invalid request data",
            })
            return
        }

        authService := services.NewAuthService(db)

        err := authService.Register(
            req.Name,
            req.Email,
            req.Phone,
            req.Password,
            "teacher",
        )

        if err != nil {
            switch {
            case errors.Is(err, services.ErrInvalidInput):
                c.JSON(http.StatusBadRequest, gin.H{
                    "error": "Please provide valid teacher information",
                })
            case errors.Is(err, services.ErrEmailExists):
                c.JSON(http.StatusConflict, gin.H{
                    "error": "Email already registered",
                })
            default:
                c.JSON(http.StatusInternalServerError, gin.H{
                    "error": "Teacher creation failed",
                })
            }
            return
        }

        c.JSON(http.StatusCreated, gin.H{
            "message": "Teacher account created successfully",
        })
    }
}


func AdminUpdateTeacher(db *sql.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		id, err := strconv.ParseInt(c.Param("id"), 10, 64)
		if err != nil || id <= 0 {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid teacher ID"})
			return
		}

		var req struct {
			Name  string `json:"name"`
			Email string `json:"email"`
			Phone string `json:"phone"`
		}

		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request"})
			return
		}

		req.Name = strings.TrimSpace(req.Name)
		req.Email = strings.ToLower(strings.TrimSpace(req.Email))
		req.Phone = strings.TrimSpace(req.Phone)

		parsedEmail, err := mail.ParseAddress(req.Email)
		if req.Name == "" || err != nil || parsedEmail.Address != req.Email {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid name or email"})
			return
		}

		var exists int
		err = db.QueryRow(`
			SELECT COUNT(*)
			FROM users
			WHERE id = ? AND role = 'teacher'
		`, id).Scan(&exists)

		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Database error"})
			return
		}

		if exists == 0 {
			c.JSON(http.StatusNotFound, gin.H{"error": "Teacher not found"})
			return
		}

		var duplicate int
		err = db.QueryRow(`
			SELECT COUNT(*)
			FROM users
			WHERE email = ? AND id != ?
		`, req.Email, id).Scan(&duplicate)

		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Database error"})
			return
		}

		if duplicate > 0 {
			c.JSON(http.StatusConflict, gin.H{"error": "Email already registered"})
			return
		}

		_, err = db.Exec(`
			UPDATE users
			SET name = ?, email = ?, phone = ?
			WHERE id = ? AND role = 'teacher'
		`, req.Name, req.Email, req.Phone, id)

		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to update teacher"})
			return
		}

		c.JSON(http.StatusOK, gin.H{
			"message": "Teacher updated successfully",
		})
	}
}

func AdminUpdateTeacherStatus(db *sql.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		id, err := strconv.ParseInt(c.Param("id"), 10, 64)
		if err != nil || id <= 0 {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid teacher ID"})
			return
		}

		var req struct {
			Status string `json:"status"`
		}

		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request"})
			return
		}

		req.Status = strings.ToLower(strings.TrimSpace(req.Status))

		if req.Status != "active" && req.Status != "inactive" {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid status"})
			return
		}

		result, err := db.Exec(`
			UPDATE users
			SET status = ?
			WHERE id = ? AND role = 'teacher'
		`, req.Status, id)

		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to update status"})
			return
		}

		affected, err := result.RowsAffected()
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Database error"})
			return
		}

		if affected == 0 {
			c.JSON(http.StatusNotFound, gin.H{"error": "Teacher not found"})
			return
		}

		c.JSON(http.StatusOK, gin.H{
			"message": "Teacher status updated successfully",
			"status":  req.Status,
		})
	}
}

func AdminResetTeacherPassword(db *sql.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		id, err := strconv.ParseInt(c.Param("id"), 10, 64)
		if err != nil || id <= 0 {
			c.JSON(http.StatusBadRequest, gin.H{
				"error": "Invalid teacher ID",
			})
			return
		}

		var req struct {
			Password string `json:"password"`
		}

		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{
				"error": "Invalid request",
			})
			return
		}

		if len(req.Password) < 8 {
			c.JSON(http.StatusBadRequest, gin.H{
				"error": "Password must be at least 8 characters",
			})
			return
		}

		// Check teacher exists
		var exists int
		err = db.QueryRow(`
			SELECT COUNT(*)
			FROM users
			WHERE id = ? AND role = 'teacher'
		`, id).Scan(&exists)

		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{
				"error": "Database error",
			})
			return
		}

		if exists == 0 {
			c.JSON(http.StatusNotFound, gin.H{
				"error": "Teacher not found",
			})
			return
		}

		// Generate bcrypt hash
		hashedPassword, err := bcrypt.GenerateFromPassword(
			[]byte(req.Password),
			bcrypt.DefaultCost,
		)

		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{
				"error": "Password hashing failed",
			})
			return
		}

		// Update password and invalidate existing sessions
		tx, err := db.Begin()
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{
				"error": "Database transaction failed",
			})
			return
		}
		defer tx.Rollback()

		_, err = tx.Exec(`
			UPDATE users
			SET password_hash = ?
			WHERE id = ? AND role = 'teacher'
		`, string(hashedPassword), id)

		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{
				"error": "Password update failed",
			})
			return
		}

		_, err = tx.Exec(`
			DELETE FROM sessions
			WHERE user_id = ?
		`, id)

		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{
				"error": "Failed to invalidate teacher sessions",
			})
			return
		}

		if err := tx.Commit(); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{
				"error": "Password reset failed",
			})
			return
		}

		c.JSON(http.StatusOK, gin.H{
			"message": "Teacher password reset successfully",
		})
	}
}
