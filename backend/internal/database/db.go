package database

import (
	"database/sql"
	"fmt"
	"time"

	_ "github.com/lib/pq"
)

// Open открывает пул соединений с настроенными лимитами.
// Без SetMaxOpenConns database/sql держит неограниченное число соединений
// и под нагрузкой упирается в max_connections самого Postgres.
func Open(dsn string) (*sql.DB, error) {
	db, err := sql.Open("postgres", dsn)
	if err != nil {
		return nil, fmt.Errorf("не удалось открыть подключение к БД: %w", err)
	}

	db.SetMaxOpenConns(25)
	db.SetMaxIdleConns(10)
	db.SetConnMaxLifetime(30 * time.Minute)
	db.SetConnMaxIdleTime(5 * time.Minute)

	return db, nil
}

// WaitForReady пингует БД, пока она не ответит или не выйдет время.
// Нужно при старте в Docker: контейнер API может подняться раньше Postgres.
func WaitForReady(db *sql.DB, timeout time.Duration) error {
	deadline := time.Now().Add(timeout)
	var lastErr error

	for time.Now().Before(deadline) {
		if lastErr = db.Ping(); lastErr == nil {
			return nil
		}
		time.Sleep(500 * time.Millisecond)
	}

	return fmt.Errorf("БД не ответила за %s: %w", timeout, lastErr)
}
