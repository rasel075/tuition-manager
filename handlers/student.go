
package handlers

import (
    "database/sql"
    "net/http"
    "strconv"

    "github.com/gin-gonic/gin"
    "tuition-manager/models"
)

// Add Student
func CreateStudent(db *sql.DB) gin.HandlerFunc {
    return func(c *gin.Context) {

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
            (name, phone, class, school, subject, monthly_fee, joining_date, status)
            VALUES (?, ?, ?, ?, ?, ?, ?, ?)
        `,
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

        c.JSON(http.StatusCreated, gin.H{
            "message": "Student created successfully",
            "student": student,
        })
    }
}

// Get All Students
func GetStudents(db *sql.DB) gin.HandlerFunc {
    return func(c *gin.Context) {

        search := c.Query("search")

        query := `
            SELECT id, name, phone, class, school,
                   subject, monthly_fee, joining_date, status
            FROM students
        `

        var rows *sql.Rows
        var err error

        if search != "" {
            query += " WHERE name LIKE ? OR phone LIKE ?"
            rows, err = db.Query(query, "%"+search+"%", "%"+search+"%")
        } else {
            rows, err = db.Query(query)
        }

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

        id, err := strconv.Atoi(c.Param("id"))
        if err != nil || id <= 0 {
            c.JSON(http.StatusBadRequest, gin.H{
                "error": "Invalid student ID",
            })
            return
        }

        var s models.Student

        err = db.QueryRow(`
            SELECT id, name, phone, class, school,
                   subject, monthly_fee, joining_date, status
            FROM students
            WHERE id = ?
        `, id).Scan(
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
            WHERE id = ?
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

        id, err := strconv.Atoi(c.Param("id"))
        if err != nil || id <= 0 {
            c.JSON(http.StatusBadRequest, gin.H{
                "error": "Invalid student ID",
            })
            return
        }

        result, err := db.Exec(
            "DELETE FROM students WHERE id = ?", id,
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
