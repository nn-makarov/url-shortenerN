package handler

import (
	"database/sql"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	chimw "github.com/go-chi/chi/v5/middleware"

	"url-shortener/internal/config"
	"url-shortener/internal/httpx"
	"url-shortener/internal/middleware"
	"url-shortener/internal/repository"
	"url-shortener/internal/service"
)

// App держит собранные зависимости и роутер.
type App struct {
	Router    http.Handler
	Analytics *service.AnalyticsService
	limiter   *middleware.RateLimiter
}

// Close освобождает фоновые ресурсы.
func (a *App) Close() {
	if a.limiter != nil {
		a.limiter.Stop()
	}
}

// NewApp собирает всю цепочку зависимостей и маршруты.
// Раньше это делалось прямо в main.go вперемешку с обработчиками.
func NewApp(db *sql.DB, cfg *config.Config) *App {
	userRepo := repository.NewUserRepository(db)
	linkRepo := repository.NewLinkRepository(db)
	clickRepo := repository.NewClickRepository(db)

	authService := service.NewAuthService(userRepo, cfg.JWTSecret, cfg.JWTTTL)
	linkService := service.NewLinkService(linkRepo, cfg.BaseURL)
	analyticsService := service.NewAnalyticsService(clickRepo)

	authHandler := NewAuthHandler(authService)
	linkHandler := NewLinkHandler(linkService)
	analyticsHandler := NewAnalyticsHandler(analyticsService, linkService)
	redirectHandler := NewRedirectHandler(linkService, analyticsService)

	limiter := middleware.NewRateLimiter(cfg.RateLimitRPM)
	// Вход и регистрация лимитируются жёстче: это главная цель перебора.
	authLimiter := middleware.NewRateLimiter(maxInt(cfg.RateLimitRPM/8, 10))

	r := chi.NewRouter()

	r.Use(chimw.RequestID)
	r.Use(chimw.RealIP)
	r.Use(chimw.Logger)
	r.Use(chimw.Recoverer)
	r.Use(chimw.Timeout(15 * time.Second))
	r.Use(middleware.CORS(cfg.CORSOrigins))
	r.Use(limiter.Middleware)

	r.Get("/health", Health)

	r.Route("/api", func(r chi.Router) {
		r.Route("/auth", func(r chi.Router) {
			r.Use(authLimiter.Middleware)
			r.Post("/register", authHandler.Register)
			r.Post("/login", authHandler.Login)
		})

		r.Group(func(r chi.Router) {
			r.Use(middleware.Auth(cfg.JWTSecret))

			r.Route("/links", func(r chi.Router) {
				r.Post("/", linkHandler.Create)
				r.Get("/", linkHandler.List)
				r.Get("/{id}", linkHandler.Get)
				r.Put("/{id}", linkHandler.Update)
				r.Delete("/{id}", linkHandler.Delete)
				r.Get("/{id}/analytics", analyticsHandler.Get)
			})
		})

		r.NotFound(func(w http.ResponseWriter, r *http.Request) {
			httpx.Error(w, http.StatusNotFound, "not_found", "эндпоинт не найден")
		})
	})

	// Публичный редирект. Регистрируется последним: статические
	// сегменты (/api, /health) в chi всё равно имеют приоритет.
	r.Get("/{code}", redirectHandler.Redirect)
	r.Post("/{code}", redirectHandler.Unlock)

	return &App{Router: r, Analytics: analyticsService, limiter: limiter}
}

func maxInt(a, b int) int {
	if a > b {
		return a
	}
	return b
}
