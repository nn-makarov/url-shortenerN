package models

import (
	"strings"
	"testing"
	"time"
)

func TestValidateAlias(t *testing.T) {
	tests := []struct {
		name    string
		alias   string
		wantErr error
	}{
		{"обычный алиас", "my-link", nil},
		{"с цифрами", "link123", nil},
		{"с подчёркиванием", "my_link", nil},
		{"верхний регистр нормализуется", "MyLink", nil},
		{"ровно 32 символа", strings.Repeat("a", 32), nil},
		{"пустой", "", ErrInvalidAlias},
		{"слишком короткий", "ab", ErrInvalidAlias},
		{"33 символа", strings.Repeat("a", 33), ErrInvalidAlias},
		{"с пробелом", "my link", ErrInvalidAlias},
		{"со слешем", "my/link", ErrInvalidAlias},
		{"с точкой", "my.link", ErrInvalidAlias},
		{"зарезервировано: api", "api", ErrReservedAlias},
		{"зарезервировано: health", "health", ErrReservedAlias},
		{"зарезервировано в другом регистре", "HEALTH", ErrReservedAlias},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := ValidateAlias(NormalizeAlias(tt.alias))
			if err != tt.wantErr {
				t.Fatalf("ValidateAlias(%q) = %v, ожидалось %v", tt.alias, err, tt.wantErr)
			}
		})
	}
}

// Алиас длиной 32 символа обязан проходить: колонка short_code расширена
// до VARCHAR(32), раньше при VARCHAR(10) такой алиас падал уже в БД.
func TestAliasFitsShortCodeColumn(t *testing.T) {
	alias := strings.Repeat("x", MaxAliasLength)
	if err := ValidateAlias(alias); err != nil {
		t.Fatalf("алиас максимальной длины отклонён: %v", err)
	}
}

func TestValidateOriginalURL(t *testing.T) {
	tests := []struct {
		name    string
		url     string
		wantErr error
	}{
		{"https", "https://example.com/a/b?c=1", nil},
		{"http", "http://example.com", nil},
		{"пустой", "", ErrEmptyURL},
		{"только пробелы", "   ", ErrEmptyURL},
		{"без схемы", "example.com", ErrInvalidURL},
		{"javascript", "javascript:alert(1)", ErrUnsupportedHost},
		{"ftp", "ftp://example.com/file", ErrUnsupportedHost},
		{"data-uri", "data:text/html;base64,PHNjcmlwdD4=", ErrUnsupportedHost},
		{"схема без хоста", "https://", ErrInvalidURL},
		{"слишком длинный", "https://example.com/" + strings.Repeat("a", 2100), ErrURLTooLong},
		{"ровно на границе", "https://e.com/" + strings.Repeat("a", 2048-14), nil},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := ValidateOriginalURL(tt.url)
			if err != tt.wantErr {
				t.Fatalf("ValidateOriginalURL(%q) = %v, ожидалось %v", tt.url, err, tt.wantErr)
			}
		})
	}
}

func TestGenerateShortCodeLengthAndAlphabet(t *testing.T) {
	code, err := GenerateShortCode()
	if err != nil {
		t.Fatalf("неожиданная ошибка: %v", err)
	}
	if len(code) != ShortCodeLength {
		t.Fatalf("длина кода = %d, ожидалось %d", len(code), ShortCodeLength)
	}
	for _, ch := range code {
		if !strings.ContainsRune(alphabet, ch) {
			t.Fatalf("код содержит символ вне алфавита: %q", ch)
		}
	}
}

// Раньше math/rand пересеивался time.Now().UnixNano() на каждый вызов,
// поэтому коды, сгенерированные подряд, могли совпасть.
func TestGenerateShortCodeIsUnique(t *testing.T) {
	const iterations = 5000

	seen := make(map[string]bool, iterations)
	for i := 0; i < iterations; i++ {
		code, err := GenerateShortCode()
		if err != nil {
			t.Fatalf("неожиданная ошибка на итерации %d: %v", i, err)
		}
		if seen[code] {
			t.Fatalf("коллизия короткого кода %q на итерации %d", code, i)
		}
		seen[code] = true
	}
}

func TestIsExpired(t *testing.T) {
	past := time.Now().Add(-time.Hour)
	future := time.Now().Add(time.Hour)

	tests := []struct {
		name string
		link Link
		want bool
	}{
		{"без срока", Link{}, false},
		{"истёкшая", Link{ExpiresAt: &past}, true},
		{"ещё живая", Link{ExpiresAt: &future}, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.link.IsExpired(); got != tt.want {
				t.Fatalf("IsExpired() = %v, ожидалось %v", got, tt.want)
			}
		})
	}
}
