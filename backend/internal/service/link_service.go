package service

import (
	"context"
	"errors"
	"fmt"
	"time"

	"url-shortener/internal/models"
	"url-shortener/internal/repository"
)

// maxCodeAttempts ограничивает подбор свободного короткого кода.
// Раньше цикл был бесконечным (for {}) — при проблемах с БД запрос
// висел бы до таймаута клиента.
const maxCodeAttempts = 6

type LinkService struct {
	links   *repository.LinkRepository
	baseURL string
}

func NewLinkService(links *repository.LinkRepository, baseURL string) *LinkService {
	return &LinkService{links: links, baseURL: baseURL}
}

// decorate дополняет ссылку вычисляемыми полями для ответа API.
func (s *LinkService) decorate(link *models.Link) *models.Link {
	link.ShortURL = s.baseURL + "/" + link.ShortCode
	link.HasPassword = link.PasswordHash != ""
	return link
}

// Create валидирует запрос и сохраняет новую ссылку.
func (s *LinkService) Create(ctx context.Context, userID int64, req *models.CreateLinkRequest) (*models.Link, error) {
	originalURL, err := models.ValidateOriginalURL(req.OriginalURL)
	if err != nil {
		return nil, fmt.Errorf("%w: %s", ErrValidation, err)
	}

	if req.ExpiresAt != nil && !req.ExpiresAt.After(time.Now()) {
		return nil, fmt.Errorf("%w: %s", ErrValidation, models.ErrExpiresInPast)
	}
	if len(req.Description) > 500 {
		return nil, fmt.Errorf("%w: описание не длиннее 500 символов", ErrValidation)
	}

	link := &models.Link{
		UserID:      userID,
		OriginalURL: originalURL,
		Description: req.Description,
		ExpiresAt:   req.ExpiresAt,
		IsActive:    true,
	}

	if req.Password != "" {
		if err := models.ValidatePassword(req.Password); err != nil {
			return nil, fmt.Errorf("%w: %s", ErrValidation, err)
		}
		hash, err := models.HashPassword(req.Password)
		if err != nil {
			return nil, fmt.Errorf("не удалось захешировать пароль ссылки: %w", err)
		}
		link.PasswordHash = hash
	}

	if req.CustomAlias != "" {
		alias := models.NormalizeAlias(req.CustomAlias)
		if err := models.ValidateAlias(alias); err != nil {
			return nil, fmt.Errorf("%w: %s", ErrValidation, err)
		}

		link.CustomAlias = alias
		link.ShortCode = alias

		if err := s.links.Create(ctx, link); err != nil {
			if errors.Is(err, repository.ErrConflict) {
				return nil, fmt.Errorf("%w: алиас уже занят", ErrConflict)
			}
			return nil, err
		}

		return s.decorate(link), nil
	}

	// Проверка "занят ли код" и вставка не атомарны, поэтому ловим
	// конфликт уникального индекса и пробуем следующий код.
	for attempt := 0; attempt < maxCodeAttempts; attempt++ {
		code, err := models.GenerateShortCode()
		if err != nil {
			return nil, err
		}
		link.ShortCode = code

		err = s.links.Create(ctx, link)
		if err == nil {
			return s.decorate(link), nil
		}
		if !errors.Is(err, repository.ErrConflict) {
			return nil, err
		}
	}

	return nil, fmt.Errorf("не удалось подобрать свободный короткий код за %d попыток", maxCodeAttempts)
}

// Get возвращает ссылку владельца. Истёкшая ссылка отдаётся как есть:
// владелец должен видеть её в списке и в аналитике.
func (s *LinkService) Get(ctx context.Context, linkID, userID int64) (*models.Link, error) {
	link, err := s.links.GetByID(ctx, linkID, userID)
	if errors.Is(err, repository.ErrNotFound) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	return s.decorate(link), nil
}

// Resolve находит ссылку по короткому коду для публичного редиректа
// и проверяет, что по ней вообще можно переходить.
func (s *LinkService) Resolve(ctx context.Context, shortCode string) (*models.Link, error) {
	link, err := s.links.GetByShortCode(ctx, shortCode)
	if errors.Is(err, repository.ErrNotFound) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	if !link.IsActive {
		return nil, ErrLinkDisabled
	}
	if link.IsExpired() {
		return nil, ErrLinkExpired
	}
	return s.decorate(link), nil
}

// VerifyLinkPassword проверяет пароль ссылки.
// Раньше пароль писался в БД, но при редиректе не проверялся вовсе:
// защита была отмечена в README как готовая, а пускала всех.
func (s *LinkService) VerifyLinkPassword(link *models.Link, password string) error {
	if link.PasswordHash == "" {
		return nil
	}
	if password == "" {
		return ErrPasswordRequired
	}
	if !models.VerifyPassword(link.PasswordHash, password) {
		return ErrWrongPassword
	}
	return nil
}

// List возвращает страницу ссылок пользователя и общее количество.
func (s *LinkService) List(ctx context.Context, userID int64, limit, offset int) ([]models.Link, int64, error) {
	if limit < 1 {
		limit = 20
	}
	if limit > 100 {
		limit = 100
	}
	if offset < 0 {
		offset = 0
	}

	links, total, err := s.links.ListByUserID(ctx, userID, limit, offset)
	if err != nil {
		return nil, 0, err
	}

	for i := range links {
		s.decorate(&links[i])
	}

	return links, total, nil
}

// Update меняет описание и/или активность ссылки.
func (s *LinkService) Update(ctx context.Context, linkID, userID int64, req *models.UpdateLinkRequest) (*models.Link, error) {
	if req.Description == nil && req.IsActive == nil {
		return nil, fmt.Errorf("%w: %s", ErrValidation, ErrNothingToUpdate)
	}
	if req.Description != nil && len(*req.Description) > 500 {
		return nil, fmt.Errorf("%w: описание не длиннее 500 символов", ErrValidation)
	}

	err := s.links.Update(ctx, linkID, userID, req)
	if errors.Is(err, repository.ErrNotFound) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}

	return s.Get(ctx, linkID, userID)
}

// Delete удаляет ссылку владельца.
func (s *LinkService) Delete(ctx context.Context, linkID, userID int64) error {
	err := s.links.Delete(ctx, linkID, userID)
	if errors.Is(err, repository.ErrNotFound) {
		return ErrNotFound
	}
	return err
}
