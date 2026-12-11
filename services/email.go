
package services

import (
	"fmt"
	"net/mail"
	"net/smtp"
	"os"
	"strconv"
	"strings"
)

// SendPasswordResetEmail sends a password reset link.
func SendPasswordResetEmail(toEmail, resetLink string) error {
	fromEmail := strings.TrimSpace(os.Getenv("SMTP_EMAIL"))
	appPassword := strings.ReplaceAll(
		os.Getenv("SMTP_APP_PASSWORD"), " ", "",
	)

	host := os.Getenv("SMTP_HOST")
	port := os.Getenv("SMTP_PORT")

	fmt.Printf(
    "SMTP DEBUG: email_configured=%t host=%s port=%s password_length=%d\n",
    fromEmail != "",
    host,
    port,
    len(appPassword),
)

	if host == "" {
		host = "smtp.gmail.com"
	}

	if port == "" {
		port = "587"
	}

	if fromEmail == "" || appPassword == "" {
		return fmt.Errorf("SMTP email configuration is missing")
	}

	if _, err := strconv.Atoi(port); err != nil {
		return fmt.Errorf("invalid SMTP port")
	}

	recipient, err := mail.ParseAddress(toEmail)
	if err != nil || recipient.Address != toEmail {
		return fmt.Errorf("invalid recipient email")
	}

	if strings.ContainsAny(resetLink, "\r\n") {
		return fmt.Errorf("invalid reset link")
	}

	subject := "Password Reset - Tuition Manager"

	body := fmt.Sprintf(
		"Hello,\r\n\r\n"+
			"We received a request to reset your Tuition Manager password.\r\n\r\n"+
			"Click the link below to set a new password:\r\n\r\n"+
			"%s\r\n\r\n"+
			"This link expires in 15 minutes and can only be used once.\r\n\r\n"+
			"If you did not request this, you can ignore this email.\r\n\r\n"+
			"Tuition Manager Team",
		resetLink,
	)

	message := []byte(
		"From: Tuition Manager <" + fromEmail + ">\r\n" +
			"To: " + recipient.Address + "\r\n" +
			"Subject: " + subject + "\r\n" +
			"MIME-Version: 1.0\r\n" +
			"Content-Type: text/plain; charset=UTF-8\r\n" +
			"\r\n" +
			body,
	)

	auth := smtp.PlainAuth(
		"",
		fromEmail,
		appPassword,
		host,
	)

	address := host + ":" + port

	if err := smtp.SendMail(
		address,
		auth,
		fromEmail,
		[]string{recipient.Address},
		message,
	); err != nil {
		return fmt.Errorf("password reset email sending failed: %w", err)
	}

	return nil
}
