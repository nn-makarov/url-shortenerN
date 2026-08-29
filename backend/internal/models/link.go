package models

import (
	"crypto/rand"
	"errors"
	"fmt"
	"math/big"
	"net/url"
	"strings"
	"time"
)

const (
	// ShortCodeLength — длина автогенерируемого кода.
	ShortCodeLength = 7
	// MaxAliasLength совпадает с VARCHAR(32) в схеме.
	MaxAliasLength = 32
	MinAliasLength = 3
	maxURLLength   = 2048
)

var (
	ErrEmptyURL        = errors.New("не указан original_url")
	ErrInvalidURL      = errors.New("некорректный URL")
	ErrURLTooLong      = errors.New("ссылка длиннее 2048 символов")
	ErrUnsupportedHost = errors.New("разрешены только схемы http и https")
	ErrInvalidAlias    = errors.New("алиас может содержать только a-z, 0-9, дефис и подчёркивание, длина 3–32 символа")
	ErrReservedAlias   = errors.New("этот алиас зарезервирован системой")
	ErrExpiresInPast   = errors.New("дата истечения должна быть в будущем")
)

// reservedCodes — пути, которые обслуживает само приложение.
// Без этого списка алиас "api" или "health" создавал ссылку,
// на которую невозможно перейти: роутер отдавал бы системный обработчик.
var reservedCodes = map[string]bool{
	"api": true, "health": true, "healthz": true, "metrics": true,
	"admin": true, "login": true, "logout": true, "register": true,
	"dashboard": true, "analytics": true, "settings": true,
	"static": true, "assets": true, "public": true, "docs": true,
	"favicon.ico": true, "robots.txt": true, "sitemap.xml": true,
}

const alphabet = "abcdefghijkmnopqrstuvwxyzABCDEFGHJKLMNPQRSTUVWXYZ23456789"

// Link — сокращённая ссылка.
type Link struct {
	ID               int64      `json:"id"`
	UserID           int64      `json:"user_id"`
	ShortCode        string     `json:"short_code"`
	ShortURL         string     `json:"short_url"`
	OriginalURL      string     `json:"original_url"`
	CustomAlias      string     `json:"custom_alias,omitempty"`
	Description      string     `json:"description,omitempty"`
	HasPassword      bool       `json:"has_password"`
	PasswordHash     string     `json:"-"`
	ExpiresAt        *time.Time `json:"expires_at,omitempty"`
	IsActive         bool       `json:"is_active"`
	CreatedAt        time.Time  `json:"created_at"`
	UpdatedAt        time.Time  `json:"updated_at"`
	LastAccessedAt   *time.Time `json:"last_accessed_at,omitempty"`
	ClickCount       int64      `json:"click_count"`
	UniqueClickCount int64      `json:"unique_click_count"`
}

type CreateLinkRequest struct {
	OriginalURL string     `json:"original_url"`
	CustomAlias string     `json:"custom_alias,omitempty"`
	Description string     `json:"description,omitempty"`
	Password    string     `json:"password,omitempty"`
	ExpiresAt   *time.Time `json:"expires_at,omitempty"`
}

// UpdateLinkRequest использует указатели, чтобы отличить "поле не передали"
// от "поле передали пустым". Раньше описание нельзя было очистить:
// пустая строка трактовалась как "не обновлять".
type UpdateLinkRequest struct {
	Description *string `json:"description,omitempty"`
	IsActive    *bool   `json:"is_active,omitempty"`
}

// IsExpired сообщает, истёк ли срок жизни ссылки.
func (l *Link) IsExpired() bool {
	return l.ExpiresAt != nil && time.Now().After(*l.ExpiresAt)
}

// GenerateShortCode возвращает криптостойкий случайный код.
// Раньше использовался math/rand, пересеваемый time.Now().UnixNano() на
// каждый вызов: коды были предсказуемы, а чужие ссылки — перебираемы.
func GenerateShortCode() (string, error) {
	max := big.NewInt(int64(len(alphabet)))
	buf := make([]byte, ShortCodeLength)

	for i := range buf {
		n, err := rand.Int(rand.Reader, max)
		if err != nil {
			return "", fmt.Errorf("не удалось сгенерировать короткий код: %w", err)
		}
		buf[i] = alphabet[n.Int64()]
	}

	return string(buf), nil
}

// NormalizeAlias приводит алиас к нижнему регистру.
func NormalizeAlias(alias string) string {
	return strings.ToLower(strings.TrimSpace(alias))
}

// ValidateAlias проверяет алиас на формат, длину и пересечение с системными путями.
func ValidateAlias(alias string) error {
	alias = NormalizeAlias(alias)

	if len(alias) < MinAliasLength || len(alias) > MaxAliasLength {
		return ErrInvalidAlias
	}
	for _, ch := range alias {
		ok := (ch >= 'a' && ch <= 'z') || (ch >= '0' && ch <= '9') || ch == '-' || ch == '_'
		if !ok {
			return ErrInvalidAlias
		}
	}
	if reservedCodes[alias] {
		return ErrReservedAlias
	}
	return nil
}

// ValidateOriginalURL проверяет целевой адрес.
func ValidateOriginalURL(raw string) (string, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return "", ErrEmptyURL
	}
	if len(raw) > maxURLLength {
		return "", ErrURLTooLong
	}

	parsed, err := url.ParseRequestURI(raw)
	if err != nil {
		return "", ErrInvalidURL
	}
	if parsed.Scheme != "http" && parsed.Scheme != "https" {
		return "", ErrUnsupportedHost
	}
	if parsed.Host == "" {
		return "", ErrInvalidURL
	}

	return raw, nil
}
