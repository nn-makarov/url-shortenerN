package handler

import (
	"errors"
	"log"
	"net/http"

	"url-shortener/internal/httpx"
	"url-shortener/internal/service"
)

// writeServiceError переводит ошибку сервиса в HTTP-ответ.
// Раньше каждый хендлер делал http.Error(w, err.Error(), 400) или 404
// наугад: ошибка БД могла уехать клиенту как 400 вместе с текстом запроса.
func writeServiceError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, service.ErrNotFound):
		httpx.Error(w, http.StatusNotFound, "not_found", "ссылка не найдена")
	case errors.Is(err, service.ErrConflict):
		httpx.Error(w, http.StatusConflict, "conflict", userMessage(err))
	case errors.Is(err, service.ErrValidation):
		httpx.Error(w, http.StatusBadRequest, "validation_error", userMessage(err))
	case errors.Is(err, service.ErrInvalidLogin):
		httpx.Error(w, http.StatusUnauthorized, "invalid_credentials", "неверный email или пароль")
	case errors.Is(err, service.ErrLinkExpired):
		httpx.Error(w, http.StatusGone, "link_expired", "срок действия ссылки истёк")
	case errors.Is(err, service.ErrLinkDisabled):
		httpx.Error(w, http.StatusGone, "link_disabled", "ссылка отключена владельцем")
	default:
		// Внутренние ошибки логируем целиком, наружу отдаём общее сообщение,
		// чтобы не светить структуру БД в теле ответа.
		log.Printf("[error] %v", err)
		httpx.Error(w, http.StatusInternalServerError, "internal_error", "внутренняя ошибка сервера")
	}
}

// userMessage отдаёт текст ошибки, безопасный для показа пользователю.
func userMessage(err error) string {
	return err.Error()
}
