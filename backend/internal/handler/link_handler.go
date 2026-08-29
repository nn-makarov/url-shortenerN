package handler

import (
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"

	"url-shortener/internal/httpx"
	"url-shortener/internal/middleware"
	"url-shortener/internal/models"
	"url-shortener/internal/service"
)

// LinkHandler обслуживает CRUD по ссылкам.
//
// Все методы теперь имеют обычную сигнатуру http.HandlerFunc.
// Раньше было GetLink(w, r, id int), из-за чего в main.go приходилось
// оборачивать каждый маршрут в почти одинаковое замыкание с strconv.Atoi.
type LinkHandler struct {
	links *service.LinkService
}

func NewLinkHandler(links *service.LinkService) *LinkHandler {
	return &LinkHandler{links: links}
}

// listResponse — ответ со страницей ссылок.
type listResponse struct {
	Data    []models.Link `json:"data"`
	Total   int64         `json:"total"`
	Page    int           `json:"page"`
	Limit   int           `json:"limit"`
	HasMore bool          `json:"has_more"`
}

func (h *LinkHandler) Create(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.UserID(r)
	if !ok {
		httpx.Error(w, http.StatusUnauthorized, "unauthorized", "требуется авторизация")
		return
	}

	var req models.CreateLinkRequest
	if err := httpx.DecodeJSON(w, r, &req); err != nil {
		httpx.Error(w, http.StatusBadRequest, "invalid_body", "не удалось разобрать тело запроса")
		return
	}

	link, err := h.links.Create(r.Context(), userID, &req)
	if err != nil {
		writeServiceError(w, err)
		return
	}

	httpx.JSON(w, http.StatusCreated, link)
}

func (h *LinkHandler) List(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.UserID(r)
	if !ok {
		httpx.Error(w, http.StatusUnauthorized, "unauthorized", "требуется авторизация")
		return
	}

	page := queryInt(r, "page", 1, 1, 1_000_000)
	limit := queryInt(r, "limit", 20, 1, 100)

	links, total, err := h.links.List(r.Context(), userID, limit, (page-1)*limit)
	if err != nil {
		writeServiceError(w, err)
		return
	}

	httpx.JSON(w, http.StatusOK, listResponse{
		Data:  links,
		Total: total,
		Page:  page,
		Limit: limit,
		// total теперь настоящее количество ссылок пользователя,
		// а не len() текущей страницы, поэтому фронт может листать.
		HasMore: int64(page*limit) < total,
	})
}

func (h *LinkHandler) Get(w http.ResponseWriter, r *http.Request) {
	userID, linkID, ok := h.identify(w, r)
	if !ok {
		return
	}

	link, err := h.links.Get(r.Context(), linkID, userID)
	if err != nil {
		writeServiceError(w, err)
		return
	}

	httpx.JSON(w, http.StatusOK, link)
}

func (h *LinkHandler) Update(w http.ResponseWriter, r *http.Request) {
	userID, linkID, ok := h.identify(w, r)
	if !ok {
		return
	}

	var req models.UpdateLinkRequest
	if err := httpx.DecodeJSON(w, r, &req); err != nil {
		httpx.Error(w, http.StatusBadRequest, "invalid_body", "не удалось разобрать тело запроса")
		return
	}

	link, err := h.links.Update(r.Context(), linkID, userID, &req)
	if err != nil {
		writeServiceError(w, err)
		return
	}

	httpx.JSON(w, http.StatusOK, link)
}

func (h *LinkHandler) Delete(w http.ResponseWriter, r *http.Request) {
	userID, linkID, ok := h.identify(w, r)
	if !ok {
		return
	}

	if err := h.links.Delete(r.Context(), linkID, userID); err != nil {
		writeServiceError(w, err)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

// identify достаёт пользователя из контекста и id ссылки из пути.
func (h *LinkHandler) identify(w http.ResponseWriter, r *http.Request) (userID, linkID int64, ok bool) {
	userID, ok = middleware.UserID(r)
	if !ok {
		httpx.Error(w, http.StatusUnauthorized, "unauthorized", "требуется авторизация")
		return 0, 0, false
	}

	linkID, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil || linkID <= 0 {
		httpx.Error(w, http.StatusBadRequest, "invalid_id", "некорректный идентификатор ссылки")
		return 0, 0, false
	}

	return userID, linkID, true
}

func queryInt(r *http.Request, key string, fallback, min, max int) int {
	raw := r.URL.Query().Get(key)
	if raw == "" {
		return fallback
	}

	value, err := strconv.Atoi(raw)
	if err != nil || value < min {
		return fallback
	}
	if value > max {
		return max
	}

	return value
}
