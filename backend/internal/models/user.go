package models

import (
	"errors"
	"net/mail"
	"strings"
	"time"

	"golang.org/x/crypto/bcrypt"
)

const (
	// MinPasswordLength поднят с 6 до 8 символов.
	MinPasswordLength = 8
	// MaxPasswordLength — жёсткий предел bcrypt. Всё, что длиннее 72 байт,
	// bcrypt молча обрезает, поэтому лучше отказать явно.
	MaxPasswordLength = 72
)

var (
	ErrInvalidEmail    = errors.New("некорректный email")
	ErrPasswordTooWeak = errors.New("пароль должен быть не короче 8 символов")
	ErrPasswordTooLong = errors.New("пароль должен быть не длиннее 72 символов")
)

// User — пользователь системы.
type User struct {
	ID           int64     `json:"id"`
	Email        string    `json:"email"`
	PasswordHash string    `json:"-"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}

type RegisterRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

type LoginRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

type AuthResponse struct {
	ID    int64  `json:"id"`
	Email string `json:"email"`
	Token string `json:"token"`
}

// NormalizeEmail приводит email к каноничному виду для хранения и поиска.
func NormalizeEmail(email string) string {
	return strings.ToLower(strings.TrimSpace(email))
}

// ValidateEmail проверяет формат адреса. Раньше проверки не было вообще,
// хотя в контракте она была описана.
func ValidateEmail(email string) error {
	email = NormalizeEmail(email)
	if email == "" || len(email) > 255 {
		return ErrInvalidEmail
	}
	addr, err := mail.ParseAddress(email)
	if err != nil || addr.Address != email || !strings.Contains(email, ".") {
		return ErrInvalidEmail
	}
	return nil
}

// ValidatePassword проверяет длину пароля в байтах (не в рунах):
// кириллический пароль из 40 символов — это уже 80 байт.
func ValidatePassword(password string) error {
	switch {
	case len(password) < MinPasswordLength:
		return ErrPasswordTooWeak
	case len(password) > MaxPasswordLength:
		return ErrPasswordTooLong
	}
	return nil
}

func HashPassword(password string) (string, error) {
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return "", err
	}
	return string(hash), nil
}

func VerifyPassword(hashedPassword, password string) bool {
	return bcrypt.CompareHashAndPassword([]byte(hashedPassword), []byte(password)) == nil
}
