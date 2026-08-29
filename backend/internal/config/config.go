package config

import (
	"crypto/rand"
	"encoding/base64"
	"fmt"
	"log"
	"os"
	"strconv"
	"strings"
	"time"
)

// Config хранит всю конфигурацию приложения.
// Это единственное место, где читается окружение.
type Config struct {
	Env          string
	Port         string
	DatabaseURL  string
	JWTSecret    []byte
	JWTTTL       time.Duration
	CORSOrigins  []string
	BaseURL      string // публичный адрес, на котором отдаются короткие ссылки
	RateLimitRPM int    // запросов в минуту с одного IP
	ReadTimeout  time.Duration
	WriteTimeout time.Duration
	IdleTimeout  time.Duration
}

// Известные небезопасные значения секрета: в продакшене они запрещены.
var insecureSecrets = map[string]bool{
	"":                                    true,
	"dev-secret-key":                      true,
	"dev-secret-key-change-in-production": true,
	"your-super-secret-key-change-in-production": true,
	"my-super-secret-development-key-12345":      true,
	"secret":                                     true,
	"change-me":                                  true,
}

// Load читает конфигурацию из окружения и валидирует её.
func Load() (*Config, error) {
	cfg := &Config{
		Env:          getenv("ENV", "development"),
		Port:         getenv("PORT", "8080"),
		DatabaseURL:  getenv("DATABASE_URL", "postgres://postgres:postgres@localhost:5432/url_shortener?sslmode=disable"),
		JWTTTL:       24 * time.Hour,
		BaseURL:      strings.TrimRight(getenv("BASE_URL", "http://localhost:8080"), "/"),
		RateLimitRPM: getenvInt("RATE_LIMIT_RPM", 120),
		ReadTimeout:  10 * time.Second,
		WriteTimeout: 20 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	for _, o := range strings.Split(getenv("CORS_ORIGINS", "http://localhost:3000,http://localhost:5173"), ",") {
		if o = strings.TrimSpace(o); o != "" {
			cfg.CORSOrigins = append(cfg.CORSOrigins, strings.TrimRight(o, "/"))
		}
	}

	secret := os.Getenv("JWT_SECRET")
	isProd := cfg.Env == "production"

	switch {
	case isProd && insecureSecrets[secret]:
		// Раньше здесь стоял дефолт "dev-secret-key-change-in-production", лежавший
		// в публичном репозитории: любой мог подписать себе токен с чужим user_id.
		// Теперь продакшен просто не стартует без нормального секрета.
		return nil, fmt.Errorf("JWT_SECRET не задан или использует небезопасное значение по умолчанию (ENV=production)")
	case isProd && len(secret) < 32:
		return nil, fmt.Errorf("JWT_SECRET слишком короткий: нужно минимум 32 символа, получено %d", len(secret))
	case secret == "":
		generated, err := randomSecret()
		if err != nil {
			return nil, err
		}
		log.Println("[warn] JWT_SECRET не задан — сгенерирован временный ключ, все токены протухнут при рестарте")
		cfg.JWTSecret = []byte(generated)
	default:
		cfg.JWTSecret = []byte(secret)
	}

	return cfg, nil
}

func (c *Config) IsProduction() bool { return c.Env == "production" }

func randomSecret() (string, error) {
	buf := make([]byte, 32)
	if _, err := rand.Read(buf); err != nil {
		return "", fmt.Errorf("не удалось сгенерировать временный JWT-секрет: %w", err)
	}
	return base64.RawURLEncoding.EncodeToString(buf), nil
}

func getenv(key, fallback string) string {
	if v := strings.TrimSpace(os.Getenv(key)); v != "" {
		return v
	}
	return fallback
}

func getenvInt(key string, fallback int) int {
	if v := strings.TrimSpace(os.Getenv(key)); v != "" {
		if n, err := strconv.Atoi(v); err == nil && n > 0 {
			return n
		}
	}
	return fallback
}
