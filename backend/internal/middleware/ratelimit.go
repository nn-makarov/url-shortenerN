package middleware

import (
	"net"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"time"

	"url-shortener/internal/httpx"
)

// RateLimiter — простой token bucket на каждый IP.
// В README рейт-лимит был указан как готовая мера защиты, но в коде
// его не существовало: /api/auth/login можно было брутфорсить без ограничений.
type RateLimiter struct {
	mu      sync.Mutex
	buckets map[string]*bucket

	capacity   float64       // burst
	refillRate float64       // токенов в секунду
	ttl        time.Duration // после этого простоя запись выбрасывается
	stop       chan struct{}
}

type bucket struct {
	tokens   float64
	lastSeen time.Time
}

// NewRateLimiter создаёт лимитер на requestsPerMinute запросов с одного IP.
func NewRateLimiter(requestsPerMinute int) *RateLimiter {
	if requestsPerMinute < 1 {
		requestsPerMinute = 60
	}

	rl := &RateLimiter{
		buckets:    make(map[string]*bucket),
		capacity:   float64(requestsPerMinute),
		refillRate: float64(requestsPerMinute) / 60.0,
		ttl:        10 * time.Minute,
		stop:       make(chan struct{}),
	}

	go rl.janitor()
	return rl
}

// allow списывает токен и сообщает, пропускать ли запрос.
func (rl *RateLimiter) allow(key string) (bool, time.Duration) {
	now := time.Now()

	rl.mu.Lock()
	defer rl.mu.Unlock()

	b, ok := rl.buckets[key]
	if !ok {
		rl.buckets[key] = &bucket{tokens: rl.capacity - 1, lastSeen: now}
		return true, 0
	}

	elapsed := now.Sub(b.lastSeen).Seconds()
	b.tokens += elapsed * rl.refillRate
	if b.tokens > rl.capacity {
		b.tokens = rl.capacity
	}
	b.lastSeen = now

	if b.tokens < 1 {
		retryAfter := time.Duration((1-b.tokens)/rl.refillRate*float64(time.Second)) + time.Second
		return false, retryAfter
	}

	b.tokens--
	return true, 0
}

// Middleware возвращает обработчик, ограничивающий частоту запросов.
func (rl *RateLimiter) Middleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if ok, retryAfter := rl.allow(clientKey(r)); !ok {
			w.Header().Set("Retry-After", strconv.Itoa(int(retryAfter.Seconds())))
			httpx.Error(w, http.StatusTooManyRequests, "rate_limited",
				"слишком много запросов, попробуйте позже")
			return
		}

		next.ServeHTTP(w, r)
	})
}

// Stop останавливает фоновую очистку.
func (rl *RateLimiter) Stop() {
	select {
	case <-rl.stop:
	default:
		close(rl.stop)
	}
}

// janitor чистит протухшие записи, чтобы карта не росла бесконечно
// и не превращалась в вектор для исчерпания памяти.
func (rl *RateLimiter) janitor() {
	ticker := time.NewTicker(time.Minute)
	defer ticker.Stop()

	for {
		select {
		case <-rl.stop:
			return
		case now := <-ticker.C:
			rl.mu.Lock()
			for key, b := range rl.buckets {
				if now.Sub(b.lastSeen) > rl.ttl {
					delete(rl.buckets, key)
				}
			}
			rl.mu.Unlock()
		}
	}
}

func clientKey(r *http.Request) string {
	if forwarded := r.Header.Get("X-Forwarded-For"); forwarded != "" {
		if first, _, ok := strings.Cut(forwarded, ","); ok {
			return strings.TrimSpace(first)
		}
		return strings.TrimSpace(forwarded)
	}
	if realIP := strings.TrimSpace(r.Header.Get("X-Real-IP")); realIP != "" {
		return realIP
	}

	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		return r.RemoteAddr
	}
	return host
}
