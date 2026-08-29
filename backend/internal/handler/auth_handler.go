package handler

import (
	"net/http"

	"url-shortener/internal/httpx"
	"url-shortener/internal/models"
	"url-shortener/internal/service"
)

// AuthHandler обрабатывает регистрацию и вход.
// Теперь он зависит от AuthService, а не от *sql.DB напрямую:
// SQL больше не живёт в HTTP-слое.
type AuthHandler struct {
	auth *service.AuthService
}

func NewAuthHandler(auth *service.AuthService) *AuthHandler {
	return &AuthHandler{auth: auth}
}

func (h *AuthHandler) Register(w http.ResponseWriter, r *http.Request) {
	var req models.RegisterRequest
	if err := httpx.DecodeJSON(w, r, &req); err != nil {
		httpx.Error(w, http.StatusBadRequest, "invalid_body", "не удалось разобрать тело запроса")
		return
	}

	resp, err := h.auth.Register(r.Context(), &req)
	if err != nil {
		writeServiceError(w, err)
		return
	}

	httpx.JSON(w, http.StatusCreated, resp)
}

func (h *AuthHandler) Login(w http.ResponseWriter, r *http.Request) {
	var req models.LoginRequest
	if err := httpx.DecodeJSON(w, r, &req); err != nil {
		httpx.Error(w, http.StatusBadRequest, "invalid_body", "не удалось разобрать тело запроса")
		return
	}

	// Отладочное логирование email'ов при каждой попытке входа убрано:
	// оно попало в main отдельным коммитом и складывало персональные данные
	// в общий лог.
	resp, err := h.auth.Login(r.Context(), &req)
	if err != nil {
		writeServiceError(w, err)
		return
	}

	httpx.JSON(w, http.StatusOK, resp)
}
