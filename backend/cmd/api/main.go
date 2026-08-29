package main

import (
	"context"
	"errors"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"url-shortener/internal/config"
	"url-shortener/internal/database"
	"url-shortener/internal/handler"
)

func main() {
	if err := run(); err != nil {
		log.Fatalf("[fatal] %v", err)
	}
}

func run() error {
	cfg, err := config.Load()
	if err != nil {
		return err
	}

	db, err := database.Open(cfg.DatabaseURL)
	if err != nil {
		return err
	}
	defer db.Close()

	if err := database.WaitForReady(db, 30*time.Second); err != nil {
		return err
	}
	log.Println("[startup] подключение к БД установлено")

	// Схема накатывается самим приложением, а не руками через psql.
	if err := database.Migrate(db); err != nil {
		return err
	}

	app := handler.NewApp(db, cfg)
	defer app.Close()

	// http.ListenAndServe без таймаутов оставляет сервер открытым для
	// медленных соединений (slowloris) и висящих запросов.
	srv := &http.Server{
		Addr:              ":" + cfg.Port,
		Handler:           app.Router,
		ReadTimeout:       cfg.ReadTimeout,
		ReadHeaderTimeout: 5 * time.Second,
		WriteTimeout:      cfg.WriteTimeout,
		IdleTimeout:       cfg.IdleTimeout,
		MaxHeaderBytes:    1 << 20,
	}

	serverErr := make(chan error, 1)
	go func() {
		log.Printf("[startup] сервер слушает на :%s (env=%s, base_url=%s)", cfg.Port, cfg.Env, cfg.BaseURL)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			serverErr <- err
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, os.Interrupt, syscall.SIGTERM)

	select {
	case err := <-serverErr:
		return err
	case sig := <-quit:
		log.Printf("[shutdown] получен сигнал %s, завершаем работу", sig)
	}

	// Даём активным запросам и очереди кликов дописаться,
	// вместо мгновенного обрыва соединений.
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()

	if err := srv.Shutdown(ctx); err != nil {
		log.Printf("[shutdown] сервер остановлен принудительно: %v", err)
	}
	if err := app.Analytics.Shutdown(ctx); err != nil {
		log.Printf("[shutdown] очередь кликов не успела опустеть: %v", err)
	}

	log.Println("[shutdown] завершено")
	return nil
}
