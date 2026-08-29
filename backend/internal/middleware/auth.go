package middleware

import (
	"context"
	"net/http"
	"strings"

	"github.com/golang-jwt/jwt/v4"

	"url-shortener/internal/httpx"
	"url-shortener/internal/service"
)

// ctxKey — приватный тип ключа контекста.
// Раньше использовалась голая строка "user_id": go vet ругается на это,
// и любой другой пакет мог случайно перезаписать значение.
type ctxKey string

const userIDKey ctxKey = "user_id"

// Auth проверяет Bearer-токен и кладёт userID в контекст.
func Auth(jwtSecret []byte) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			raw, ok := bearerToken(r)
			if !ok {
				httpx.Error(w, http.StatusUnauthorized, "unauthorized", "отсутствует или некорректен заголовок Authorization")
				return
			}

			claims := &service.Claims{}
			// WithValidMethods явно фиксирует HS256. Без этого keyfunc
			// отдавал секрет любому алгоритму из заголовка токена.
			token, err := jwt.ParseWithClaims(raw, claims,
				func(*jwt.Token) (any, error) { return jwtSecret, nil },
				jwt.WithValidMethods([]string{jwt.SigningMethodHS256.Alg()}),
			)
			if err != nil || !token.Valid {
				httpx.Error(w, http.StatusUnauthorized, "invalid_token", "токен недействителен или истёк")
				return
			}
			if claims.UserID <= 0 {
				httpx.Error(w, http.StatusUnauthorized, "invalid_token", "в токене нет корректного user_id")
				return
			}

			ctx := context.WithValue(r.Context(), userIDKey, claims.UserID)
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

func bearerToken(r *http.Request) (string, bool) {
	header := r.Header.Get("Authorization")
	if header == "" {
		return "", false
	}

	scheme, token, found := strings.Cut(header, " ")
	if !found || !strings.EqualFold(scheme, "Bearer") {
		return "", false
	}

	token = strings.TrimSpace(token)
	return token, token != ""
}

// UserID достаёт идентификатор пользователя из контекста.
func UserID(r *http.Request) (int64, bool) {
	userID, ok := r.Context().Value(userIDKey).(int64)
	return userID, ok && userID > 0
}
