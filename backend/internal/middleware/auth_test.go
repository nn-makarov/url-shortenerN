package middleware

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v4"

	"url-shortener/internal/service"
)

var testSecret = []byte("test-secret-key-at-least-32-bytes-long")

func signedToken(t *testing.T, claims jwt.Claims, secret []byte) string {
	t.Helper()

	token, err := jwt.NewWithClaims(jwt.SigningMethodHS256, claims).SignedString(secret)
	if err != nil {
		t.Fatalf("не удалось подписать тестовый токен: %v", err)
	}
	return token
}

func validClaims(userID int64) service.Claims {
	now := time.Now()
	return service.Claims{
		UserID: userID,
		RegisteredClaims: jwt.RegisteredClaims{
			IssuedAt:  jwt.NewNumericDate(now),
			ExpiresAt: jwt.NewNumericDate(now.Add(time.Hour)),
		},
	}
}

// okHandler фиксирует, дошёл ли запрос до защищённого обработчика.
func okHandler(gotUserID *int64) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if id, ok := UserID(r); ok {
			*gotUserID = id
		}
		w.WriteHeader(http.StatusOK)
	})
}

func TestAuthMiddleware(t *testing.T) {
	expired := service.Claims{
		UserID: 1,
		RegisteredClaims: jwt.RegisteredClaims{
			IssuedAt:  jwt.NewNumericDate(time.Now().Add(-2 * time.Hour)),
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(-time.Hour)),
		},
	}

	tests := []struct {
		name       string
		authHeader string
		wantStatus int
		wantUserID int64
	}{
		{"валидный токен", "Bearer " + signedToken(t, validClaims(7), testSecret), http.StatusOK, 7},
		{"регистр схемы не важен", "bearer " + signedToken(t, validClaims(7), testSecret), http.StatusOK, 7},
		{"нет заголовка", "", http.StatusUnauthorized, 0},
		{"без префикса Bearer", signedToken(t, validClaims(7), testSecret), http.StatusUnauthorized, 0},
		{"мусор вместо токена", "Bearer not-a-token", http.StatusUnauthorized, 0},
		{"пустой токен", "Bearer ", http.StatusUnauthorized, 0},
		{"чужая подпись", "Bearer " + signedToken(t, validClaims(7), []byte("совсем другой секрет")), http.StatusUnauthorized, 0},
		{"истёкший токен", "Bearer " + signedToken(t, expired, testSecret), http.StatusUnauthorized, 0},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var gotUserID int64

			req := httptest.NewRequest(http.MethodGet, "/api/links", nil)
			if tt.authHeader != "" {
				req.Header.Set("Authorization", tt.authHeader)
			}

			rec := httptest.NewRecorder()
			Auth(testSecret)(okHandler(&gotUserID)).ServeHTTP(rec, req)

			if rec.Code != tt.wantStatus {
				t.Fatalf("статус = %d, ожидался %d", rec.Code, tt.wantStatus)
			}
			if gotUserID != tt.wantUserID {
				t.Fatalf("userID = %d, ожидался %d", gotUserID, tt.wantUserID)
			}
		})
	}
}

// Токен с alg=none не должен приниматься: keyfunc обязан быть привязан
// к конкретному алгоритму, иначе подпись можно просто выкинуть.
func TestAuthMiddlewareRejectsNoneAlgorithm(t *testing.T) {
	token, err := jwt.NewWithClaims(jwt.SigningMethodNone, validClaims(7)).
		SignedString(jwt.UnsafeAllowNoneSignatureType)
	if err != nil {
		t.Fatalf("не удалось подготовить токен: %v", err)
	}

	var gotUserID int64
	req := httptest.NewRequest(http.MethodGet, "/api/links", nil)
	req.Header.Set("Authorization", "Bearer "+token)

	rec := httptest.NewRecorder()
	Auth(testSecret)(okHandler(&gotUserID)).ServeHTTP(rec, req)

	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("токен с alg=none принят, статус = %d", rec.Code)
	}
}

// Раньше user_id доставался как (*claims)["user_id"].(float64) без проверки:
// корректно подписанный токен без этого поля ронял горутину паникой.
func TestAuthMiddlewareRejectsTokenWithoutUserID(t *testing.T) {
	claims := jwt.MapClaims{
		"exp": time.Now().Add(time.Hour).Unix(),
		"iat": time.Now().Unix(),
	}

	var gotUserID int64
	req := httptest.NewRequest(http.MethodGet, "/api/links", nil)
	req.Header.Set("Authorization", "Bearer "+signedToken(t, claims, testSecret))

	rec := httptest.NewRecorder()
	Auth(testSecret)(okHandler(&gotUserID)).ServeHTTP(rec, req)

	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("статус = %d, ожидался 401", rec.Code)
	}
}

// Ошибки авторизации тоже должны быть JSON, иначе фронт покажет
// "[object Object]" вместо сообщения.
func TestAuthMiddlewareReturnsJSONError(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "/api/links", nil)
	rec := httptest.NewRecorder()

	var gotUserID int64
	Auth(testSecret)(okHandler(&gotUserID)).ServeHTTP(rec, req)

	var body struct {
		Error struct {
			Code    string `json:"code"`
			Message string `json:"message"`
		} `json:"error"`
	}
	if err := json.NewDecoder(rec.Body).Decode(&body); err != nil {
		t.Fatalf("ответ не является JSON: %v", err)
	}
	if body.Error.Code == "" || body.Error.Message == "" {
		t.Fatalf("в ответе нет кода или сообщения: %+v", body)
	}
}

func TestUserIDAbsentFromContext(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "/api/links", nil)

	if _, ok := UserID(req); ok {
		t.Fatal("UserID вернул значение для запроса без авторизации")
	}
}
