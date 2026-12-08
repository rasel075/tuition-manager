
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
		SELECT id, name, email, phone, password_hash,
		       role, status, created_at, updated_at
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
		&user.CreatedAt,
		&user.UpdatedAt,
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
