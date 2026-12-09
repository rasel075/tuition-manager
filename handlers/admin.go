
package handlers

import (
	"database/sql"
	"net/http"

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

		c.HTML(http.StatusOK, "layout", gin.H{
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
