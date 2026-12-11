package handlers

import (
	"errors"
	"log"
	"net/http"
	"strings"
	"database/sql"
	"net/url"
	"os"
	

	

	"github.com/gin-gonic/gin"

	"tuition-manager/middleware"
	"tuition-manager/services"
)

type AuthHandler struct {
	AuthService *services.AuthService
}

func NewAuthHandler(authService *services.AuthService) *AuthHandler {
	return &AuthHandler{
		AuthService: authService,
	}
}

// Registration request structure.
type RegisterRequest struct {
	Name     string `json:"name"`
	Email    string `json:"email"`
	Phone    string `json:"phone"`
	Password string `json:"password"`
	Role     string `json:"role"`
}

// Login request structure.
type LoginRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

// POST /api/auth/register
func (h *AuthHandler) Register(c *gin.Context) {
	var req RegisterRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Invalid request data",
		})
		return
	}

	err := h.AuthService.Register(
		req.Name,
		req.Email,
		req.Phone,
		req.Password,
		req.Role,
	)

	if err != nil {
		switch {
		case errors.Is(err, services.ErrInvalidInput):
			c.JSON(http.StatusBadRequest, gin.H{
				"error": "Please provide valid registration information",
			})
		case errors.Is(err, services.ErrEmailExists):
			c.JSON(http.StatusConflict, gin.H{
				"error": "Email already registered",
			})
		default:
			c.JSON(http.StatusInternalServerError, gin.H{
				"error": "Registration failed",
			})
		}
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"message": "Registration successful",
	})
}

// POST /api/auth/login
func (h *AuthHandler) Login(c *gin.Context) {
	var req LoginRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Invalid request data",
		})
		return
	}

	user, token, err := h.AuthService.Login(
		req.Email,
		req.Password,
	)

	if err != nil {
		log.Printf("Login error: %v", err)
		switch {
		case errors.Is(err, services.ErrInvalidLogin):
			c.JSON(http.StatusUnauthorized, gin.H{
				"error": "Invalid email or password",
			})
		case errors.Is(err, services.ErrInactiveUser):
			c.JSON(http.StatusForbidden, gin.H{
				"error": "Your account is inactive",
			})
		default:
			c.JSON(http.StatusInternalServerError, gin.H{
				"error": "Login failed",
			})
		}
		return
	}

	c.SetSameSite(http.SameSiteLaxMode)

	c.SetCookie(
		middleware.SessionCookieName,
		token,
		86400,
		"/",
		"",
		c.Request.TLS != nil,
		true,
	)

	c.JSON(http.StatusOK, gin.H{
		"message": "Login successful",
		"user": gin.H{
			"id":    user.ID,
			"name":  user.Name,
			"email": user.Email,
			"phone": user.Phone,
			"role":  user.Role,
		},
	})
}

// POST /api/auth/logout
func (h *AuthHandler) Logout(c *gin.Context) {
	token, _ := c.Cookie(middleware.SessionCookieName)

	err := h.AuthService.Logout(strings.TrimSpace(token))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Logout failed",
		})
		return
	}

	c.SetSameSite(http.SameSiteLaxMode)

	c.SetCookie(
		middleware.SessionCookieName,
		"",
		-1,
		"/",
		"",
		c.Request.TLS != nil,
		true,
	)

	c.JSON(http.StatusOK, gin.H{
		"message": "Logout successful",
	})
}

func (h *AuthHandler) Me(c *gin.Context) {
	userID, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{
			"error": "Authentication required",
		})
		return
	}

	userName, _ := c.Get("user_name")
	userEmail, _ := c.Get("user_email")
	userPhone, _ := c.Get("user_phone")
	userRole, _ := c.Get("user_role")

	c.JSON(http.StatusOK, gin.H{
		"user": gin.H{
			"id":    userID,
			"name":  userName,
			"email": userEmail,
			"phone": userPhone,
			"role":  userRole,
		},
	})
}


type UpdateProfileRequest struct {
	Name  string `json:"name"`
	Phone string `json:"phone"`
}

// PUT /api/auth/profile
func (h *AuthHandler) UpdateProfile(c *gin.Context) {
	userIDValue, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{
			"error": "Authentication required",
		})
		return
	}

	userID, ok := userIDValue.(int64)
	if !ok {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Invalid user information",
		})
		return
	}

	var req UpdateProfileRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Invalid request data",
		})
		return
	}

	err := h.AuthService.UpdateProfile(
		userID,
		req.Name,
		req.Phone,
	)

	if err != nil {
		if errors.Is(err, services.ErrInvalidInput) {
			c.JSON(http.StatusBadRequest, gin.H{
				"error": "Please provide valid profile information",
			})
			return
		}

		if errors.Is(err, sql.ErrNoRows) {
			c.JSON(http.StatusNotFound, gin.H{
				"error": "Profile not found",
			})
			return
		}

		log.Printf("Profile update error: %v", err)

		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Profile update failed",
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Profile updated successfully",
	})
}


type ChangePasswordRequest struct {
	CurrentPassword string `json:"current_password"`
	NewPassword     string `json:"new_password"`
	ConfirmPassword string `json:"confirm_password"`
}

// PUT /api/auth/password
func (h *AuthHandler) ChangePassword(c *gin.Context) {
	userIDValue, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{
			"error": "Authentication required",
		})
		return
	}

	userID, ok := userIDValue.(int64)
	if !ok {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Invalid user information",
		})
		return
	}

	var req ChangePasswordRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Invalid request data",
		})
		return
	}

	if req.NewPassword != req.ConfirmPassword {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "New password and confirmation do not match",
		})
		return
	}

	currentToken, err := c.Cookie(middleware.SessionCookieName)
if err != nil {
    c.JSON(http.StatusUnauthorized, gin.H{
        "error": "Authentication required",
    })
    return
}

err = h.AuthService.ChangePassword(
    userID,
    req.CurrentPassword,
    req.NewPassword,
    currentToken,
)

	if err != nil {
		switch {
		case errors.Is(err, services.ErrInvalidInput):
			c.JSON(http.StatusBadRequest, gin.H{
				"error": "New password must contain at least 8 characters",
			})
		case errors.Is(err, services.ErrInvalidCurrentPassword):
			c.JSON(http.StatusUnauthorized, gin.H{
				"error": "Current password is incorrect",
			})
		default:
			log.Printf("Password change error: %v", err)
			c.JSON(http.StatusInternalServerError, gin.H{
				"error": "Password change failed",
			})
		}
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Password changed successfully",
	})
}


type ForgotPasswordRequest struct {
	Email string `json:"email"`
}

// POST /api/auth/forgot-password
func (h *AuthHandler) ForgotPassword(c *gin.Context) {
	var req ForgotPasswordRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Invalid request data",
		})
		return
	}

	token, err := h.AuthService.CreatePasswordResetToken(req.Email)

	if err != nil {
		log.Printf("Password reset token creation failed: %v", err)

		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Unable to process password reset request",
		})
		return
	}

	// Use the same response whether the account exists or not.
	if token == "" {
		c.JSON(http.StatusOK, gin.H{
			"message": "If the email is registered, a password reset link will be sent.",
		})
		return
	}

	appURL := strings.TrimRight(
		strings.TrimSpace(os.Getenv("APP_URL")),
		"/",
	)

	if appURL == "" {
		log.Println("APP_URL is not configured")

		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Password reset service is unavailable",
		})
		return
	}

	resetLink := appURL + "/reset-password?token=" +
		url.QueryEscape(token)

	err = services.SendPasswordResetEmail(
		strings.TrimSpace(req.Email),
		resetLink,
	)

	if err != nil {
		log.Printf("Password reset email failed: %v", err)

		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Unable to send password reset email",
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "If the email is registered, a password reset link will be sent.",
	})
}

type ResetPasswordRequest struct {
	Token           string `json:"token"`
	NewPassword     string `json:"new_password"`
	ConfirmPassword string `json:"confirm_password"`
}

// POST /api/auth/reset-password
func (h *AuthHandler) ResetPassword(c *gin.Context) {
	var req ResetPasswordRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Invalid request data",
		})
		return
	}

	if req.NewPassword != req.ConfirmPassword {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Passwords do not match",
		})
		return
	}

	err := h.AuthService.ResetPassword(
		req.Token,
		req.NewPassword,
	)

	if err != nil {
		switch {
		case errors.Is(err, services.ErrInvalidInput):
			c.JSON(http.StatusBadRequest, gin.H{
				"error": "Password must contain at least 8 characters",
			})

		case errors.Is(err, services.ErrInvalidResetToken):
			c.JSON(http.StatusBadRequest, gin.H{
				"error": "Reset link is invalid or expired",
			})

		default:
			log.Printf("Password reset error: %v", err)
			c.JSON(http.StatusInternalServerError, gin.H{
				"error": "Password reset failed",
			})
		}
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Password reset successful. Please login with your new password.",
	})
}
