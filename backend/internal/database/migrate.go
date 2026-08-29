package database

import (
	"database/sql"
	"embed"
	"fmt"
	"io/fs"
	"log"
	"sort"
)

//go:embed migrations/*.sql
var migrationFiles embed.FS

// Migrate применяет ещё не накатанные миграции внутри транзакций.
// Раньше схема жила в трёх местах (DESIGN.md, migration_day2.sql и
// несуществующий schema.sql), а накатывать её надо было руками.
func Migrate(db *sql.DB) error {
	if _, err := db.Exec(`
		CREATE TABLE IF NOT EXISTS schema_migrations (
			version    TEXT PRIMARY KEY,
			applied_at TIMESTAMPTZ NOT NULL DEFAULT now()
		)`); err != nil {
		return fmt.Errorf("не удалось создать schema_migrations: %w", err)
	}

	entries, err := fs.Glob(migrationFiles, "migrations/*.sql")
	if err != nil {
		return fmt.Errorf("не удалось прочитать миграции: %w", err)
	}
	sort.Strings(entries)

	for _, name := range entries {
		var applied bool
		if err := db.QueryRow(
			`SELECT EXISTS(SELECT 1 FROM schema_migrations WHERE version = $1)`, name,
		).Scan(&applied); err != nil {
			return fmt.Errorf("не удалось проверить миграцию %s: %w", name, err)
		}
		if applied {
			continue
		}

		body, err := migrationFiles.ReadFile(name)
		if err != nil {
			return fmt.Errorf("не удалось прочитать %s: %w", name, err)
		}

		tx, err := db.Begin()
		if err != nil {
			return fmt.Errorf("не удалось начать транзакцию для %s: %w", name, err)
		}
		if _, err := tx.Exec(string(body)); err != nil {
			_ = tx.Rollback()
			return fmt.Errorf("миграция %s упала: %w", name, err)
		}
		if _, err := tx.Exec(`INSERT INTO schema_migrations (version) VALUES ($1)`, name); err != nil {
			_ = tx.Rollback()
			return fmt.Errorf("не удалось записать версию %s: %w", name, err)
		}
		if err := tx.Commit(); err != nil {
			return fmt.Errorf("не удалось закоммитить %s: %w", name, err)
		}

		log.Printf("[migrate] применена %s", name)
	}

	return nil
}
