package middleware

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func doRequest(t *testing.T, h http.Handler, ip string) int {
	t.Helper()

	req := httptest.NewRequest(http.MethodGet, "/health", nil)
	req.RemoteAddr = ip + ":12345"

	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec.Code
}

func TestRateLimiterBlocksAfterBurst(t *testing.T) {
	rl := NewRateLimiter(5)
	defer rl.Stop()

	h := rl.Middleware(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))

	for i := 0; i < 5; i++ {
		if code := doRequest(t, h, "192.0.2.1"); code != http.StatusOK {
			t.Fatalf("запрос %d отклонён со статусом %d, ожидался 200", i+1, code)
		}
	}

	if code := doRequest(t, h, "192.0.2.1"); code != http.StatusTooManyRequests {
		t.Fatalf("шестой запрос = %d, ожидался 429", code)
	}
}

// Лимит должен считаться отдельно для каждого клиента,
// иначе один активный пользователь блокирует всех остальных.
func TestRateLimiterIsPerClient(t *testing.T) {
	rl := NewRateLimiter(2)
	defer rl.Stop()

	h := rl.Middleware(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))

	doRequest(t, h, "192.0.2.1")
	doRequest(t, h, "192.0.2.1")

	if code := doRequest(t, h, "192.0.2.1"); code != http.StatusTooManyRequests {
		t.Fatalf("первый клиент не заблокирован: %d", code)
	}
	if code := doRequest(t, h, "192.0.2.2"); code != http.StatusOK {
		t.Fatalf("второй клиент заблокирован заодно с первым: %d", code)
	}
}

func TestRateLimiterSetsRetryAfter(t *testing.T) {
	rl := NewRateLimiter(1)
	defer rl.Stop()

	h := rl.Middleware(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))

	req := httptest.NewRequest(http.MethodGet, "/health", nil)
	req.RemoteAddr = "192.0.2.9:1111"
	h.ServeHTTP(httptest.NewRecorder(), req)

	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)

	if rec.Code != http.StatusTooManyRequests {
		t.Fatalf("статус = %d, ожидался 429", rec.Code)
	}
	if rec.Header().Get("Retry-After") == "" {
		t.Fatal("отсутствует заголовок Retry-After")
	}
}
