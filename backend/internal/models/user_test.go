package models

import (
	"strings"
	"testing"
)

func TestValidateEmail(t *testing.T) {
	valid := []string{"user@example.com", "USER@Example.COM", " user@example.com ", "a.b+c@sub.example.co.uk"}
	for _, email := range valid {
		t.Run("valid/"+email, func(t *testing.T) {
			if err := ValidateEmail(email); err != nil {
				t.Fatalf("ValidateEmail(%q) = %v, ожидался nil", email, err)
			}
		})
	}

	invalid := []string{"", "not-an-email", "@example.com", "user@", "user example.com", "user@localhost"}
	for _, email := range invalid {
		t.Run("invalid/"+email, func(t *testing.T) {
			if err := ValidateEmail(email); err == nil {
				t.Fatalf("ValidateEmail(%q) = nil, ожидалась ошибка", email)
			}
		})
	}
}

func TestNormalizeEmail(t *testing.T) {
	if got := NormalizeEmail("  USER@Example.COM "); got != "user@example.com" {
		t.Fatalf("NormalizeEmail = %q", got)
	}
}

func TestValidatePassword(t *testing.T) {
	tests := []struct {
		name     string
		password string
		wantErr  error
	}{
		{"нормальный", "supersecret", nil},
		{"ровно 8", "12345678", nil},
		{"7 символов", "1234567", ErrPasswordTooWeak},
		{"пустой", "", ErrPasswordTooWeak},
		{"73 байта", strings.Repeat("a", 73), ErrPasswordTooLong},
		// Кириллица занимает 2 байта на символ: 40 символов = 80 байт,
		// bcrypt такое молча обрезал бы до 72.
		{"кириллица длиннее лимита bcrypt", strings.Repeat("я", 40), ErrPasswordTooLong},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if err := ValidatePassword(tt.password); err != tt.wantErr {
				t.Fatalf("ValidatePassword = %v, ожидалось %v", err, tt.wantErr)
			}
		})
	}
}

func TestHashAndVerifyPassword(t *testing.T) {
	hash, err := HashPassword("correct-horse")
	if err != nil {
		t.Fatalf("HashPassword: %v", err)
	}
	if hash == "correct-horse" {
		t.Fatal("пароль сохранён в открытом виде")
	}
	if !VerifyPassword(hash, "correct-horse") {
		t.Fatal("верный пароль не прошёл проверку")
	}
	if VerifyPassword(hash, "wrong-password") {
		t.Fatal("неверный пароль прошёл проверку")
	}
	if VerifyPassword("не-хеш", "correct-horse") {
		t.Fatal("повреждённый хеш прошёл проверку")
	}
}
