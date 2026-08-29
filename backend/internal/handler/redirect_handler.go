package handler

import (
	"errors"
	"html/template"
	"net/http"

	"github.com/go-chi/chi/v5"

	"url-shortener/internal/httpx"
	"url-shortener/internal/service"
)

// RedirectHandler обслуживает публичный переход по короткой ссылке.
// Раньше эта логика жила прямо в main.go внутри анонимной функции.
type RedirectHandler struct {
	links     *service.LinkService
	analytics *service.AnalyticsService
}

func NewRedirectHandler(links *service.LinkService, analytics *service.AnalyticsService) *RedirectHandler {
	return &RedirectHandler{links: links, analytics: analytics}
}

// Redirect обрабатывает GET /{code}.
func (h *RedirectHandler) Redirect(w http.ResponseWriter, r *http.Request) {
	code := chi.URLParam(r, "code")

	link, err := h.links.Resolve(r.Context(), code)
	if err != nil {
		h.writePublicError(w, err)
		return
	}

	if link.HasPassword {
		// Пароль есть — показываем форму, а не пропускаем дальше.
		h.renderPasswordForm(w, code, "", http.StatusUnauthorized)
		return
	}

	h.finish(w, r, link.ID, link.OriginalURL)
}

// Unlock обрабатывает POST /{code} — отправку формы с паролем.
func (h *RedirectHandler) Unlock(w http.ResponseWriter, r *http.Request) {
	code := chi.URLParam(r, "code")

	link, err := h.links.Resolve(r.Context(), code)
	if err != nil {
		h.writePublicError(w, err)
		return
	}

	if err := r.ParseForm(); err != nil {
		h.renderPasswordForm(w, code, "Не удалось прочитать форму", http.StatusBadRequest)
		return
	}

	switch err := h.links.VerifyLinkPassword(link, r.PostFormValue("password")); {
	case errors.Is(err, service.ErrPasswordRequired):
		h.renderPasswordForm(w, code, "Введите пароль", http.StatusUnauthorized)
		return
	case errors.Is(err, service.ErrWrongPassword):
		h.renderPasswordForm(w, code, "Неверный пароль", http.StatusUnauthorized)
		return
	case err != nil:
		h.writePublicError(w, err)
		return
	}

	h.finish(w, r, link.ID, link.OriginalURL)
}

// finish фиксирует клик и отправляет пользователя на целевой адрес.
func (h *RedirectHandler) finish(w http.ResponseWriter, r *http.Request, linkID int64, target string) {
	// Данные достаём синхронно, запись в БД уходит в фоновую очередь.
	h.analytics.Enqueue(service.ClickFromRequest(r, linkID))

	// 302, а не 301. Постоянный редирект браузеры кешируют навсегда:
	// повторные переходы не доходили до сервера, статистика занижалась,
	// а отключить или удалить ссылку было уже невозможно.
	w.Header().Set("Cache-Control", "no-store, no-cache, must-revalidate")
	http.Redirect(w, r, target, http.StatusFound)
}

// writePublicError отвечает браузеру HTML, а API-клиенту — JSON.
func (h *RedirectHandler) writePublicError(w http.ResponseWriter, err error) {
	status, title := http.StatusNotFound, "Ссылка не найдена"

	switch {
	case errors.Is(err, service.ErrLinkExpired):
		status, title = http.StatusGone, "Срок действия ссылки истёк"
	case errors.Is(err, service.ErrLinkDisabled):
		status, title = http.StatusGone, "Ссылка отключена владельцем"
	case errors.Is(err, service.ErrNotFound):
	default:
		writeServiceError(w, err)
		return
	}

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(status)
	_ = messageTemplate.Execute(w, map[string]any{"Title": title})
}

func (h *RedirectHandler) renderPasswordForm(w http.ResponseWriter, code, errMsg string, status int) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(status)

	// html/template экранирует code и сообщение об ошибке автоматически.
	_ = passwordTemplate.Execute(w, map[string]any{"Code": code, "Error": errMsg})
}

// Health — проверка живости сервиса.
func Health(w http.ResponseWriter, r *http.Request) {
	httpx.JSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

var (
	messageTemplate = template.Must(template.New("message").Parse(
		`<!doctype html><html lang="ru"><head><meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1">
<title>{{.Title}}</title>
<style>body{margin:0;min-height:100vh;display:flex;align-items:center;justify-content:center;
font-family:system-ui,-apple-system,"Segoe UI",Roboto,sans-serif;background:#f1f5f9;color:#0f172a}
.box{background:#fff;padding:2rem 2.5rem;border-radius:12px;box-shadow:0 10px 30px rgba(15,23,42,.08);text-align:center}
h1{font-size:1.25rem;margin:0}</style></head>
<body><div class="box"><h1>{{.Title}}</h1></div></body></html>`))

	passwordTemplate = template.Must(template.New("password").Parse(
		`<!doctype html><html lang="ru"><head><meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1">
<title>Ссылка защищена паролем</title>
<style>body{margin:0;min-height:100vh;display:flex;align-items:center;justify-content:center;
font-family:system-ui,-apple-system,"Segoe UI",Roboto,sans-serif;background:#f1f5f9;color:#0f172a}
.box{background:#fff;padding:2rem;border-radius:12px;box-shadow:0 10px 30px rgba(15,23,42,.08);width:100%;max-width:360px}
h1{font-size:1.25rem;margin:0 0 .5rem}p{color:#64748b;margin:0 0 1.25rem;font-size:.925rem}
input{width:100%;box-sizing:border-box;padding:.7rem .85rem;border:1px solid #cbd5e1;border-radius:8px;font-size:1rem}
button{width:100%;margin-top:.75rem;padding:.7rem;border:0;border-radius:8px;background:#2563eb;color:#fff;
font-size:1rem;font-weight:600;cursor:pointer}button:hover{background:#1d4ed8}
.err{color:#b91c1c;font-size:.875rem;margin-bottom:.75rem}</style></head>
<body><div class="box">
<h1>Ссылка защищена</h1>
<p>Введите пароль, чтобы перейти дальше.</p>
{{if .Error}}<div class="err">{{.Error}}</div>{{end}}
<form method="post" action="/{{.Code}}">
  <input type="password" name="password" placeholder="Пароль" autofocus required>
  <button type="submit">Перейти</button>
</form>
</div></body></html>`))
)
