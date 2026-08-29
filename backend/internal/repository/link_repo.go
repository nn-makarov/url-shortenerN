package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"url-shortener/internal/models"
)

// Колонки в одном порядке для всех SELECT'ов.
// COALESCE нужен, потому что custom_alias / description / password_hash
// теперь хранят NULL, а не пустую строку: скан NULL в Go-строку падает
// с "converting NULL to string is unsupported".
const linkColumns = `
	id, user_id, short_code, original_url,
	COALESCE(custom_alias, '')  AS custom_alias,
	COALESCE(description, '')   AS description,
	COALESCE(password_hash, '') AS password_hash,
	expires_at, is_active, created_at, updated_at,
	last_accessed_at, click_count, unique_click_count`

type LinkRepository struct {
	db *sql.DB
}

func NewLinkRepository(db *sql.DB) *LinkRepository {
	return &LinkRepository{db: db}
}

func scanLink(row interface{ Scan(...any) error }) (*models.Link, error) {
	link := &models.Link{}

	err := row.Scan(
		&link.ID, &link.UserID, &link.ShortCode, &link.OriginalURL,
		&link.CustomAlias, &link.Description, &link.PasswordHash,
		&link.ExpiresAt, &link.IsActive, &link.CreatedAt, &link.UpdatedAt,
		&link.LastAccessedAt, &link.ClickCount, &link.UniqueClickCount,
	)
	if err != nil {
		return nil, err
	}

	link.HasPassword = link.PasswordHash != ""
	return link, nil
}

// Create сохраняет ссылку. NULLIF превращает пустые строки в NULL,
// иначе вторая ссылка без алиаса ловила duplicate key по UNIQUE (custom_alias).
func (r *LinkRepository) Create(ctx context.Context, link *models.Link) error {
	err := r.db.QueryRowContext(ctx, `
		INSERT INTO links (
			user_id, short_code, original_url, custom_alias,
			description, password_hash, expires_at, is_active
		) VALUES (
			$1, $2, $3, NULLIF($4, ''),
			NULLIF($5, ''), NULLIF($6, ''), $7, $8
		)
		RETURNING id, created_at, updated_at`,
		link.UserID, link.ShortCode, link.OriginalURL, link.CustomAlias,
		link.Description, link.PasswordHash, link.ExpiresAt, link.IsActive,
	).Scan(&link.ID, &link.CreatedAt, &link.UpdatedAt)

	if isUniqueViolation(err) {
		return ErrConflict
	}
	if err != nil {
		return fmt.Errorf("не удалось создать ссылку: %w", err)
	}

	link.HasPassword = link.PasswordHash != ""
	return nil
}

// GetByID возвращает ссылку конкретного владельца.
func (r *LinkRepository) GetByID(ctx context.Context, id, userID int64) (*models.Link, error) {
	row := r.db.QueryRowContext(ctx,
		`SELECT `+linkColumns+` FROM links WHERE id = $1 AND user_id = $2`, id, userID)

	link, err := scanLink(row)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("не удалось получить ссылку: %w", err)
	}

	return link, nil
}

// GetByShortCode ищет ссылку по коду — публичный путь редиректа.
func (r *LinkRepository) GetByShortCode(ctx context.Context, shortCode string) (*models.Link, error) {
	row := r.db.QueryRowContext(ctx,
		`SELECT `+linkColumns+` FROM links WHERE short_code = $1`, shortCode)

	link, err := scanLink(row)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("не удалось получить ссылку: %w", err)
	}

	return link, nil
}

// ListByUserID возвращает страницу ссылок и общее количество.
// Раньше total считался как len(links) — то есть размер текущей страницы,
// и фронт не мог понять, есть ли ещё данные.
func (r *LinkRepository) ListByUserID(ctx context.Context, userID int64, limit, offset int) ([]models.Link, int64, error) {
	var total int64
	if err := r.db.QueryRowContext(ctx,
		`SELECT COUNT(*) FROM links WHERE user_id = $1`, userID,
	).Scan(&total); err != nil {
		return nil, 0, fmt.Errorf("не удалось посчитать ссылки: %w", err)
	}

	rows, err := r.db.QueryContext(ctx, `
		SELECT `+linkColumns+`
		FROM links
		WHERE user_id = $1
		ORDER BY created_at DESC, id DESC
		LIMIT $2 OFFSET $3`,
		userID, limit, offset)
	if err != nil {
		return nil, 0, fmt.Errorf("не удалось получить список ссылок: %w", err)
	}
	defer rows.Close()

	links := make([]models.Link, 0, limit)
	for rows.Next() {
		link, err := scanLink(rows)
		if err != nil {
			return nil, 0, fmt.Errorf("не удалось прочитать ссылку: %w", err)
		}
		links = append(links, *link)
	}
	if err := rows.Err(); err != nil {
		return nil, 0, fmt.Errorf("ошибка при обходе списка ссылок: %w", err)
	}

	return links, total, nil
}

// Update обновляет описание и/или флаг активности.
// COALESCE позволяет не собирать SQL конкатенацией строк в цикле.
func (r *LinkRepository) Update(ctx context.Context, id, userID int64, req *models.UpdateLinkRequest) error {
	var description sql.NullString
	if req.Description != nil {
		description = sql.NullString{String: *req.Description, Valid: true}
	}

	var isActive sql.NullBool
	if req.IsActive != nil {
		isActive = sql.NullBool{Bool: *req.IsActive, Valid: true}
	}

	result, err := r.db.ExecContext(ctx, `
		UPDATE links
		SET description = CASE WHEN $1::bool THEN NULLIF($2::text, '') ELSE description END,
		    is_active   = COALESCE($3::bool, is_active),
		    updated_at  = now()
		WHERE id = $4 AND user_id = $5`,
		description.Valid, description.String, isActive, id, userID)
	if err != nil {
		return fmt.Errorf("не удалось обновить ссылку: %w", err)
	}

	affected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("не удалось прочитать результат обновления: %w", err)
	}
	if affected == 0 {
		return ErrNotFound
	}

	return nil
}

// Delete удаляет ссылку владельца. Клики уходят каскадом.
func (r *LinkRepository) Delete(ctx context.Context, id, userID int64) error {
	result, err := r.db.ExecContext(ctx,
		`DELETE FROM links WHERE id = $1 AND user_id = $2`, id, userID)
	if err != nil {
		return fmt.Errorf("не удалось удалить ссылку: %w", err)
	}

	affected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("не удалось прочитать результат удаления: %w", err)
	}
	if affected == 0 {
		return ErrNotFound
	}

	return nil
}

// ShortCodeExists проверяет занятость кода (и как short_code, и как алиас).
func (r *LinkRepository) ShortCodeExists(ctx context.Context, code string) (bool, error) {
	var exists bool
	err := r.db.QueryRowContext(ctx, `
		SELECT EXISTS(
			SELECT 1 FROM links WHERE short_code = $1 OR custom_alias = $1
		)`, code).Scan(&exists)
	if err != nil {
		return false, fmt.Errorf("не удалось проверить короткий код: %w", err)
	}
	return exists, nil
}
