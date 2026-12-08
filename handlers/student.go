
package handlers

import (
	"database/sql"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"tuition-manager/models"
)

// Get authenticated teacher ID.
func getTeacherID(c *gin.Context) (int64, bool) {
	userID, exists := c.Get("user_id")
	if !exists {
		return 0, false
	}

	id, ok := userID.(int64)
	return id, ok && id > 0
}

// Add Student
func CreateStudent(db *sql.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		teacherID, ok := getTeacherID(c)
		if !ok {
			c.JSON(http.StatusUnauthorized, gin.H{
				"error": "Authentication required",
			})
			return
		}

		var student models.Student

		if err := c.ShouldBindJSON(&student); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{
				"error": err.Error(),
			})
			return
		}

		if student.Name == "" || student.JoiningDate == "" || student.MonthlyFee <= 0 {
			c.JSON(http.StatusBadRequest, gin.H{
				"error": "Name, joining date and valid monthly fee are required",
			})
			return
		}

		if student.Status == "" {
			student.Status = "active"
		}

		result, err := db.Exec(`
			INSERT INTO students
			(user_id, name, phone, class, school, subject,
			 monthly_fee, joining_date, status)
			VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)
		`,
			teacherID,
			student.Name,
			student.Phone,
			student.Class,
			student.School,
			student.Subject,
			student.MonthlyFee,
			student.JoiningDate,
			student.Status,
		)

		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{
				"error": err.Error(),
			})
			return
		}

		id, _ := result.LastInsertId()
		student.ID = int(id)
		student.UserID = teacherID

		c.JSON(http.StatusCreated, gin.H{
			"message": "Student created successfully",
			"student": student,
		})
	}
}

// Get All Students
func GetStudents(db *sql.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		teacherID, ok := getTeacherID(c)
		if !ok {
			c.JSON(http.StatusUnauthorized, gin.H{
				"error": "Authentication required",
			})
			return
		}

		search := c.Query("search")

		query := `
			SELECT id, user_id, name, phone, class, school,
			       subject, monthly_fee, joining_date, status
			FROM students
			WHERE user_id = ?
		`

		args := []interface{}{teacherID}

		if search != "" {
			query += " AND (name LIKE ? OR phone LIKE ?)"
			args = append(args, "%"+search+"%", "%"+search+"%")
		}

		rows, err := db.Query(query, args...)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{
				"error": err.Error(),
			})
			return
		}
		defer rows.Close()

		students := []models.Student{}

		for rows.Next() {
			var s models.Student

			err := rows.Scan(
				&s.ID,
				&s.UserID,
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
				c.JSON(http.StatusInternalServerError, gin.H{
					"error": err.Error(),
				})
				return
			}

			students = append(students, s)
		}

		if err := rows.Err(); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{
				"error": err.Error(),
			})
			return
		}

		c.JSON(http.StatusOK, gin.H{
			"students": students,
		})
	}
}

// Get Single Student
func GetStudent(db *sql.DB) gin.HandlerFunc {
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
				"error": "Invalid student ID",
			})
			return
		}

		var s models.Student

		err = db.QueryRow(`
			SELECT id, user_id, name, phone, class, school,
			       subject, monthly_fee, joining_date, status
			FROM students
			WHERE id = ? AND user_id = ?
		`, id, teacherID).Scan(
			&s.ID,
			&s.UserID,
			&s.Name,
			&s.Phone,
			&s.Class,
			&s.School,
			&s.Subject,
			&s.MonthlyFee,
			&s.JoiningDate,
			&s.Status,
		)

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

		c.JSON(http.StatusOK, gin.H{
			"student": s,
		})
	}
}

// Update Student
func UpdateStudent(db *sql.DB) gin.HandlerFunc {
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
				"error": "Invalid student ID",
			})
			return
		}

		var student models.Student

		if err := c.ShouldBindJSON(&student); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{
				"error": err.Error(),
			})
			return
		}

		if student.Name == "" || student.JoiningDate == "" || student.MonthlyFee <= 0 {
			c.JSON(http.StatusBadRequest, gin.H{
				"error": "Name, joining date and valid monthly fee are required",
			})
			return
		}

		result, err := db.Exec(`
			UPDATE students
			SET name = ?, phone = ?, class = ?, school = ?,
			    subject = ?, monthly_fee = ?, joining_date = ?, status = ?
			WHERE id = ? AND user_id = ?
		`,
			student.Name,
			student.Phone,
			student.Class,
			student.School,
			student.Subject,
			student.MonthlyFee,
			student.JoiningDate,
			student.Status,
			id,
			teacherID,
		)

		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{
				"error": err.Error(),
			})
			return
		}

		affected, _ := result.RowsAffected()

		if affected == 0 {
			c.JSON(http.StatusNotFound, gin.H{
				"error": "Student not found",
			})
			return
		}

		c.JSON(http.StatusOK, gin.H{
			"message": "Student updated successfully",
		})
	}
}

// Delete Student
func DeleteStudent(db *sql.DB) gin.HandlerFunc {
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
				"error": "Invalid student ID",
			})
			return
		}

		result, err := db.Exec(
			"DELETE FROM students WHERE id = ? AND user_id = ?",
			id,
			teacherID,
		)

		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{
				"error": err.Error(),
			})
			return
		}

		affected, _ := result.RowsAffected()

		if affected == 0 {
			c.JSON(http.StatusNotFound, gin.H{
				"error": "Student not found",
			})
			return
		}

		c.JSON(http.StatusOK, gin.H{
			"message": "Student deleted successfully",
		})
	}
}
