package config

import (
	"strings"
	"testing"
)

// Главная дыра исходной версии: секрет по умолчанию лежал в публичном
// репозитории, поэтому кто угодно мог подписать токен с чужим user_id.
// Прод обязан падать при старте, а не работать с таким ключом.
func TestProductionRejectsInsecureSecrets(t *testing.T) {
	secrets := []string{
		"",
		"dev-secret-key",
		"dev-secret-key-change-in-production",
		"your-super-secret-key-change-in-production",
		"my-super-secret-development-key-12345",
	}

	for _, secret := range secrets {
		t.Run("secret="+secret, func(t *testing.T) {
			t.Setenv("ENV", "production")
			t.Setenv("JWT_SECRET", secret)

			if _, err := Load(); err == nil {
				t.Fatal("Load() принял небезопасный секрет в production")
			}
		})
	}
}

func TestProductionRejectsShortSecret(t *testing.T) {
	t.Setenv("ENV", "production")
	t.Setenv("JWT_SECRET", "слишком-короткий")

	if _, err := Load(); err == nil {
		t.Fatal("Load() принял короткий секрет в production")
	}
}

func TestProductionAcceptsStrongSecret(t *testing.T) {
	secret := strings.Repeat("k", 48)

	t.Setenv("ENV", "production")
	t.Setenv("JWT_SECRET", secret)

	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load() = %v, ожидался успех", err)
	}
	if string(cfg.JWTSecret) != secret {
		t.Fatal("секрет из окружения не попал в конфигурацию")
	}
	if !cfg.IsProduction() {
		t.Fatal("IsProduction() = false при ENV=production")
	}
}

// В разработке пустой секрет допустим, но должен быть случайным,
// а не предсказуемой константой.
func TestDevelopmentGeneratesRandomSecret(t *testing.T) {
	t.Setenv("ENV", "development")
	t.Setenv("JWT_SECRET", "")

	first, err := Load()
	if err != nil {
		t.Fatalf("Load() = %v", err)
	}
	second, err := Load()
	if err != nil {
		t.Fatalf("Load() = %v", err)
	}

	if len(first.JWTSecret) < 32 {
		t.Fatalf("сгенерированный секрет слишком короткий: %d байт", len(first.JWTSecret))
	}
	if string(first.JWTSecret) == string(second.JWTSecret) {
		t.Fatal("сгенерированные секреты совпали — значит они предсказуемы")
	}
}

func TestCORSOriginsParsing(t *testing.T) {
	t.Setenv("ENV", "development")
	t.Setenv("CORS_ORIGINS", "http://localhost:3000, https://app.example.com/ ,")

	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load() = %v", err)
	}

	want := []string{"http://localhost:3000", "https://app.example.com"}
	if len(cfg.CORSOrigins) != len(want) {
		t.Fatalf("origins = %v, ожидалось %v", cfg.CORSOrigins, want)
	}
	for i := range want {
		if cfg.CORSOrigins[i] != want[i] {
			t.Fatalf("origins[%d] = %q, ожидалось %q", i, cfg.CORSOrigins[i], want[i])
		}
	}
}

func TestBaseURLTrimsTrailingSlash(t *testing.T) {
	t.Setenv("ENV", "development")
	t.Setenv("BASE_URL", "https://sho.rt/")

	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load() = %v", err)
	}
	if cfg.BaseURL != "https://sho.rt" {
		t.Fatalf("BaseURL = %q", cfg.BaseURL)
	}
}
