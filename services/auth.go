package services

import (
	"crypto/rand"
	"crypto/sha256"
	"database/sql"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"fmt"
	"net/mail"
	"strings"
	"time"

	"golang.org/x/crypto/bcrypt"
	"tuition-manager/models"
)

var (
	ErrInvalidInput = errors.New("invalid input")
	ErrEmailExists  = errors.New("email already registered")
	ErrInvalidLogin = errors.New("invalid email or password")
	ErrInactiveUser = errors.New("account is inactive")
)

const (
	sessionDuration = 24 * time.Hour
)

type AuthService struct {
	DB *sql.DB
}

func NewAuthService(db *sql.DB) *AuthService {
	return &AuthService{DB: db}
}

// Register creates a new Teacher or Student account.
func (s *AuthService) Register(
	name, email, phone, password, role string,
) error {

	name = strings.TrimSpace(name)
	email = strings.ToLower(strings.TrimSpace(email))
	phone = strings.TrimSpace(phone)
	role = strings.ToLower(strings.TrimSpace(role))

	if name == "" || len(password) < 8 {
		return ErrInvalidInput
	}

	if _, err := mail.ParseAddress(email); err != nil {
		return ErrInvalidInput
	}

	// Public registration cannot create Admin accounts.
	if role != "teacher" && role != "student" {
		return ErrInvalidInput
	}

	passwordHash, err := bcrypt.GenerateFromPassword(
		[]byte(password),
		bcrypt.DefaultCost,
	)
	if err != nil {
		return fmt.Errorf("password hashing failed: %w", err)
	}

	_, err = s.DB.Exec(`
		INSERT INTO users (
			name, email, phone, password_hash, role, status
		)
		VALUES (?, ?, ?, ?, ?, 'active')
	`, name, email, phone, string(passwordHash), role)

	if err != nil {
		if strings.Contains(strings.ToLower(err.Error()), "unique") {
			return ErrEmailExists
		}
		return fmt.Errorf("user registration failed: %w", err)
	}

	return nil
}

// Login verifies credentials and creates a session.
func (s *AuthService) Login(
	email, password string,
) (*models.User, string, error) {

	email = strings.ToLower(strings.TrimSpace(email))

	var user models.User

	err := s.DB.QueryRow(`
    SELECT id, name, email, COALESCE(phone, ''), password_hash,
       role, status
FROM users
WHERE email = ?
`, email).Scan(
		&user.ID,
		&user.Name,
		&user.Email,
		&user.Phone,
		&user.PasswordHash,
		&user.Role,
		&user.Status,
	)

	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, "", ErrInvalidLogin
		}
		return nil, "", fmt.Errorf("user lookup failed: %w", err)
	}

	if user.Status != "active" {
		return nil, "", ErrInactiveUser
	}

	if err := bcrypt.CompareHashAndPassword(
		[]byte(user.PasswordHash),
		[]byte(password),
	); err != nil {
		return nil, "", ErrInvalidLogin
	}

	tokenBytes := make([]byte, 32)
	if _, err := rand.Read(tokenBytes); err != nil {
		return nil, "", fmt.Errorf("session token generation failed: %w", err)
	}

	token := base64.RawURLEncoding.EncodeToString(tokenBytes)

	hash := sha256.Sum256([]byte(token))
	tokenHash := hex.EncodeToString(hash[:])

	expiresAt := time.Now().UTC().Add(sessionDuration)

	_, err = s.DB.Exec(`
		INSERT INTO sessions (user_id, token_hash, expires_at)
		VALUES (?, ?, ?)
	`, user.ID, tokenHash, expiresAt.Format(time.RFC3339))

	if err != nil {
		return nil, "", fmt.Errorf("session creation failed: %w", err)
	}

	user.PasswordHash = ""

	return &user, token, nil
}

// Logout deletes the current session.
func (s *AuthService) Logout(token string) error {
	if token == "" {
		return nil
	}

	hash := sha256.Sum256([]byte(token))
	tokenHash := hex.EncodeToString(hash[:])

	_, err := s.DB.Exec(`
		DELETE FROM sessions WHERE token_hash = ?
	`, tokenHash)

	if err != nil {
		return fmt.Errorf("session deletion failed: %w", err)
	}

	return nil
}


// UpdateProfile updates the logged-in user's personal information.
func (s *AuthService) UpdateProfile(
	userID int64,
	name string,
	phone string,
) error {

	name = strings.TrimSpace(name)
	phone = strings.TrimSpace(phone)

	if userID <= 0 || name == "" {
		return ErrInvalidInput
	}

	if len(name) > 100 || len(phone) > 20 {
		return ErrInvalidInput
	}

	result, err := s.DB.Exec(`
		UPDATE users
		SET name = ?, phone = ?
		WHERE id = ?
	`, name, phone, userID)

	if err != nil {
		return fmt.Errorf("profile update failed: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("checking profile update failed: %w", err)
	}

	if rowsAffected == 0 {
		return sql.ErrNoRows
	}

	return nil
}


var ErrInvalidCurrentPassword = errors.New("current password is incorrect")

// ChangePassword changes the logged-in user's password.

// ChangePassword changes the password and revokes other sessions.
func (s *AuthService) ChangePassword(
	userID int64,
	currentPassword string,
	newPassword string,
	currentToken string,
) error {

	if userID <= 0 || currentPassword == "" ||
		len(newPassword) < 8 || currentToken == "" {
		return ErrInvalidInput
	}

	var passwordHash string

	err := s.DB.QueryRow(`
		SELECT password_hash
		FROM users
		WHERE id = ?
	`, userID).Scan(&passwordHash)

	if err != nil {
		return fmt.Errorf("password lookup failed: %w", err)
	}

	if err := bcrypt.CompareHashAndPassword(
		[]byte(passwordHash),
		[]byte(currentPassword),
	); err != nil {
		return ErrInvalidCurrentPassword
	}

	newPasswordHash, err := bcrypt.GenerateFromPassword(
		[]byte(newPassword),
		bcrypt.DefaultCost,
	)
	if err != nil {
		return fmt.Errorf("password hashing failed: %w", err)
	}

	tokenHash := sha256.Sum256([]byte(currentToken))
	currentTokenHash := hex.EncodeToString(tokenHash[:])

	tx, err := s.DB.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	_, err = tx.Exec(`
		UPDATE users
		SET password_hash = ?
		WHERE id = ?
	`, string(newPasswordHash), userID)

	if err != nil {
		return fmt.Errorf("password update failed: %w", err)
	}

	// Revoke all other sessions, keeping the current session.
	_, err = tx.Exec(`
		DELETE FROM sessions
		WHERE user_id = ?
		AND token_hash != ?
	`, userID, currentTokenHash)

	if err != nil {
		return fmt.Errorf("session revocation failed: %w", err)
	}

	if err := tx.Commit(); err != nil {
		return fmt.Errorf("password transaction failed: %w", err)
	}

	return nil
}


var ErrInvalidResetToken = errors.New("invalid or expired reset token")

// CreatePasswordResetToken generates a secure password reset token.
func (s *AuthService) CreatePasswordResetToken(email string) (string, error) {
	email = strings.ToLower(strings.TrimSpace(email))

	if _, err := mail.ParseAddress(email); err != nil {
		return "", ErrInvalidInput
	}

	var userID int64

	err := s.DB.QueryRow(`
		SELECT id
		FROM users
		WHERE email = ? AND status = 'active'
	`, email).Scan(&userID)

	if errors.Is(err, sql.ErrNoRows) {
		// Do not reveal whether the email exists.
		return "", nil
	}
	if err != nil {
		return "", fmt.Errorf("user lookup failed: %w", err)
	}

	tokenBytes := make([]byte, 32)
	if _, err := rand.Read(tokenBytes); err != nil {
		return "", fmt.Errorf("reset token generation failed: %w", err)
	}

	token := base64.RawURLEncoding.EncodeToString(tokenBytes)

	hash := sha256.Sum256([]byte(token))
	tokenHash := hex.EncodeToString(hash[:])

	expiresAt := time.Now().UTC().Add(15 * time.Minute)

	tx, err := s.DB.Begin()
	if err != nil {
		return "", err
	}
	defer tx.Rollback()

	// Invalidate previous reset tokens.
	_, err = tx.Exec(`
		DELETE FROM password_reset_tokens
		WHERE user_id = ?
	`, userID)
	if err != nil {
		return "", fmt.Errorf("old reset token deletion failed: %w", err)
	}

	// Store only the token hash.
	_, err = tx.Exec(`
		INSERT INTO password_reset_tokens (
			user_id, token_hash, expires_at
		)
		VALUES (?, ?, ?)
	`, userID, tokenHash, expiresAt.Format(time.RFC3339))

	if err != nil {
		return "", fmt.Errorf("reset token storage failed: %w", err)
	}

	if err := tx.Commit(); err != nil {
		return "", fmt.Errorf("reset token transaction failed: %w", err)
	}

	// Return the original token for the email link.
	return token, nil
}

// ResetPassword validates the token and changes the password.
func (s *AuthService) ResetPassword(token, newPassword string) error {
	if token == "" || len(newPassword) < 8 {
		return ErrInvalidInput
	}

	hash := sha256.Sum256([]byte(token))
	tokenHash := hex.EncodeToString(hash[:])

	now := time.Now().UTC()

	newPasswordHash, err := bcrypt.GenerateFromPassword(
		[]byte(newPassword),
		bcrypt.DefaultCost,
	)
	if err != nil {
		return fmt.Errorf("password hashing failed: %w", err)
	}

	tx, err := s.DB.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	var userID int64

	err = tx.QueryRow(`
		SELECT user_id
		FROM password_reset_tokens
		WHERE token_hash = ?
		AND used_at IS NULL
		AND expires_at > ?
	`, tokenHash, now.Format(time.RFC3339)).Scan(&userID)

	if errors.Is(err, sql.ErrNoRows) {
		return ErrInvalidResetToken
	}
	if err != nil {
		return fmt.Errorf("reset token lookup failed: %w", err)
	}

	_, err = tx.Exec(`
		UPDATE users
		SET password_hash = ?,
		    updated_at = ?
		WHERE id = ?
	`, string(newPasswordHash), now.Format(time.RFC3339), userID)

	if err != nil {
		return fmt.Errorf("password update failed: %w", err)
	}

	// Mark the token as used.
	_, err = tx.Exec(`
		UPDATE password_reset_tokens
		SET used_at = ?
		WHERE token_hash = ?
		AND used_at IS NULL
	`, now.Format(time.RFC3339), tokenHash)

	if err != nil {
		return fmt.Errorf("reset token update failed: %w", err)
	}

	// Revoke all existing sessions.
	_, err = tx.Exec(`
		DELETE FROM sessions
		WHERE user_id = ?
	`, userID)

	if err != nil {
		return fmt.Errorf("session revocation failed: %w", err)
	}

	if err := tx.Commit(); err != nil {
		return fmt.Errorf("password reset transaction failed: %w", err)
	}

	return nil
}

