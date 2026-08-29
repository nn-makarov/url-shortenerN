package repository

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"url-shortener/internal/models"
)

type ClickRepository struct {
	db *sql.DB
}

func NewClickRepository(db *sql.DB) *ClickRepository {
	return &ClickRepository{db: db}
}

// Record сохраняет клик и обновляет счётчики ссылки одной транзакцией.
//
// Раньше это были два независимых запроса из разных слоёв: строка в clicks
// писалась в AnalyticsService, а click_count увеличивался в LinkService.
// При сбое между ними счётчики расходились с фактическими кликами.
// Поле unique_click_count не обновлялось вообще и всегда оставалось нулём,
// хотя торчало в API.
func (r *ClickRepository) Record(ctx context.Context, click *models.Click) error {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("не удалось начать транзакцию клика: %w", err)
	}
	defer func() { _ = tx.Rollback() }() // no-op после успешного Commit

	// Уникальность считаем до вставки, иначе только что добавленная строка
	// сама себя посчитает как «уже был такой IP».
	var seenBefore bool
	if err := tx.QueryRowContext(ctx, `
		SELECT EXISTS(
			SELECT 1 FROM clicks WHERE link_id = $1 AND ip_address = $2
		)`, click.LinkID, click.IPAddress).Scan(&seenBefore); err != nil {
		return fmt.Errorf("не удалось проверить уникальность клика: %w", err)
	}

	if err := tx.QueryRowContext(ctx, `
		INSERT INTO clicks (
			link_id, user_agent, referrer, ip_address,
			country, city, device_type, browser, operating_system
		) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)
		RETURNING id, clicked_at`,
		click.LinkID, click.UserAgent, click.Referrer, click.IPAddress,
		click.Country, click.City, click.DeviceType, click.Browser, click.OperatingSystem,
	).Scan(&click.ID, &click.ClickedAt); err != nil {
		return fmt.Errorf("не удалось записать клик: %w", err)
	}

	uniqueDelta := 1
	if seenBefore {
		uniqueDelta = 0
	}

	if _, err := tx.ExecContext(ctx, `
		UPDATE links
		SET click_count        = click_count + 1,
		    unique_click_count = unique_click_count + $1,
		    last_accessed_at   = now()
		WHERE id = $2`, uniqueDelta, click.LinkID); err != nil {
		return fmt.Errorf("не удалось обновить счётчики ссылки: %w", err)
	}

	if err := tx.Commit(); err != nil {
		return fmt.Errorf("не удалось закоммитить клик: %w", err)
	}

	return nil
}

// Stats собирает агрегаты по ссылке.
func (r *ClickRepository) Stats(ctx context.Context, linkID int64) (*models.ClickStats, error) {
	stats := &models.ClickStats{
		ClicksByDay:     []models.DayStats{},
		ClicksByCountry: []models.CountryStats{},
		ClicksByDevice:  []models.DeviceStats{},
		ClicksByBrowser: []models.BrowserStats{},
		TopReferrers:    []models.ReferrerStats{},
	}

	if err := r.db.QueryRowContext(ctx, `
		SELECT COUNT(*), COUNT(DISTINCT ip_address)
		FROM clicks WHERE link_id = $1`, linkID,
	).Scan(&stats.TotalClicks, &stats.UniqueClicks); err != nil {
		return nil, fmt.Errorf("не удалось получить общие счётчики кликов: %w", err)
	}

	// Клики по дням.
	if err := r.each(ctx, `
		SELECT DATE(clicked_at), COUNT(*), COUNT(DISTINCT ip_address)
		FROM clicks
		WHERE link_id = $1
		GROUP BY DATE(clicked_at)
		ORDER BY 1 DESC
		LIMIT 30`, linkID, func(rows *sql.Rows) error {
		var day models.DayStats
		var date time.Time
		if err := rows.Scan(&date, &day.Count, &day.Unique); err != nil {
			return err
		}
		day.Date = date.Format("2006-01-02")
		stats.ClicksByDay = append(stats.ClicksByDay, day)
		return nil
	}); err != nil {
		return nil, fmt.Errorf("не удалось получить клики по дням: %w", err)
	}

	// Страны.
	if err := r.each(ctx, `
		SELECT country, COUNT(*)
		FROM clicks
		WHERE link_id = $1 AND country <> ''
		GROUP BY country ORDER BY 2 DESC LIMIT 20`, linkID, func(rows *sql.Rows) error {
		var item models.CountryStats
		if err := rows.Scan(&item.Country, &item.Count); err != nil {
			return err
		}
		stats.ClicksByCountry = append(stats.ClicksByCountry, item)
		return nil
	}); err != nil {
		return nil, fmt.Errorf("не удалось получить клики по странам: %w", err)
	}

	// Устройства.
	if err := r.each(ctx, `
		SELECT device_type, COUNT(*)
		FROM clicks
		WHERE link_id = $1 AND device_type <> ''
		GROUP BY device_type ORDER BY 2 DESC`, linkID, func(rows *sql.Rows) error {
		var item models.DeviceStats
		if err := rows.Scan(&item.Device, &item.Count); err != nil {
			return err
		}
		stats.ClicksByDevice = append(stats.ClicksByDevice, item)
		return nil
	}); err != nil {
		return nil, fmt.Errorf("не удалось получить клики по устройствам: %w", err)
	}

	// Браузеры.
	if err := r.each(ctx, `
		SELECT browser, COUNT(*)
		FROM clicks
		WHERE link_id = $1 AND browser <> ''
		GROUP BY browser ORDER BY 2 DESC LIMIT 10`, linkID, func(rows *sql.Rows) error {
		var item models.BrowserStats
		if err := rows.Scan(&item.Browser, &item.Count); err != nil {
			return err
		}
		stats.ClicksByBrowser = append(stats.ClicksByBrowser, item)
		return nil
	}); err != nil {
		return nil, fmt.Errorf("не удалось получить клики по браузерам: %w", err)
	}

	// Источники переходов.
	if err := r.each(ctx, `
		SELECT COALESCE(NULLIF(referrer, ''), 'direct') AS ref, COUNT(*)
		FROM clicks
		WHERE link_id = $1
		GROUP BY ref ORDER BY 2 DESC LIMIT 10`, linkID, func(rows *sql.Rows) error {
		var item models.ReferrerStats
		if err := rows.Scan(&item.Referrer, &item.Count); err != nil {
			return err
		}
		stats.TopReferrers = append(stats.TopReferrers, item)
		return nil
	}); err != nil {
		return nil, fmt.Errorf("не удалось получить источники переходов: %w", err)
	}

	return stats, nil
}

// each выполняет запрос и прогоняет каждую строку через scan,
// гарантированно закрывая rows. Раньше пять defer rows.Close() копились
// в одной функции и закрывались только на выходе из неё.
func (r *ClickRepository) each(ctx context.Context, query string, linkID int64, scan func(*sql.Rows) error) error {
	rows, err := r.db.QueryContext(ctx, query, linkID)
	if err != nil {
		return err
	}
	defer rows.Close()

	for rows.Next() {
		if err := scan(rows); err != nil {
			return err
		}
	}

	return rows.Err()
}
