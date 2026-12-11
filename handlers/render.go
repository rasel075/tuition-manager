
package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

// renderPage adds authenticated user information
// before rendering the common layout.
func renderPage(c *gin.Context, status int, data gin.H) {
	if data == nil {
		data = gin.H{}
	}

	if userID, exists := c.Get("user_id"); exists {
		data["UserID"] = userID
	}

	if userName, exists := c.Get("user_name"); exists {
		data["UserName"] = userName
	}

	if userEmail, exists := c.Get("user_email"); exists {
		data["UserEmail"] = userEmail
	}

	if userPhone, exists := c.Get("user_phone"); exists {
		data["UserPhone"] = userPhone
	}

	if userRole, exists := c.Get("user_role"); exists {
		data["UserRole"] = userRole
	}

	c.HTML(status, "layout", data)
}

// renderLoginPage renders the public login page.
func renderLoginPage(c *gin.Context, data gin.H) {
	c.HTML(http.StatusOK, "layout", data)
}
