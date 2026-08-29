package handler

import (
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"

	"url-shortener/internal/httpx"
	"url-shortener/internal/middleware"
	"url-shortener/internal/service"
)

type AnalyticsHandler struct {
	analytics *service.AnalyticsService
	links     *service.LinkService
}

func NewAnalyticsHandler(analytics *service.AnalyticsService, links *service.LinkService) *AnalyticsHandler {
	return &AnalyticsHandler{analytics: analytics, links: links}
}

type analyticsResponse struct {
	LinkID    int64  `json:"link_id"`
	ShortCode string `json:"short_code"`
	ShortURL  string `json:"short_url"`
	*serviceStats
}

// serviceStats разворачивает агрегаты в тот же объект ответа.
type serviceStats struct {
	TotalClicks  int64 `json:"total_clicks"`
	UniqueClicks int64 `json:"unique_clicks"`
	ByDay        any   `json:"by_day"`
	ByCountry    any   `json:"by_country"`
	ByDevice     any   `json:"by_device"`
	ByBrowser    any   `json:"by_browser"`
	TopReferrers any   `json:"top_referrers"`
}

// Get отдаёт статистику по ссылке владельца.
func (h *AnalyticsHandler) Get(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.UserID(r)
	if !ok {
		httpx.Error(w, http.StatusUnauthorized, "unauthorized", "требуется авторизация")
		return
	}

	linkID, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil || linkID <= 0 {
		httpx.Error(w, http.StatusBadRequest, "invalid_id", "некорректный идентификатор ссылки")
		return
	}

	// Проверяем владение. Истёкшая ссылка больше не отдаёт 404:
	// раньше LinkService.Get возвращал ошибку для просроченных ссылок,
	// и владелец не мог посмотреть их статистику.
	link, err := h.links.Get(r.Context(), linkID, userID)
	if err != nil {
		writeServiceError(w, err)
		return
	}

	stats, err := h.analytics.Stats(r.Context(), link.ID)
	if err != nil {
		writeServiceError(w, err)
		return
	}

	httpx.JSON(w, http.StatusOK, analyticsResponse{
		LinkID:    link.ID,
		ShortCode: link.ShortCode,
		ShortURL:  link.ShortURL,
		serviceStats: &serviceStats{
			TotalClicks:  stats.TotalClicks,
			UniqueClicks: stats.UniqueClicks,
			ByDay:        stats.ClicksByDay,
			ByCountry:    stats.ClicksByCountry,
			ByDevice:     stats.ClicksByDevice,
			ByBrowser:    stats.ClicksByBrowser,
			TopReferrers: stats.TopReferrers,
		},
	})
}
