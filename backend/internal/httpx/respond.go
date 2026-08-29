// Package httpx содержит общие помощники для HTTP-ответов, чтобы все
// хендлеры отдавали ошибки в одном формате.
package httpx

import (
	"encoding/json"
	"log"
	"net/http"
)

// ErrorBody — единый формат ошибки.
// Раньше бэкенд отдавал http.Error() открытым текстом, а фронт делал
// alert(err.response.data) и показывал "[object Object]".
type ErrorBody struct {
	Error ErrorDetail `json:"error"`
}

type ErrorDetail struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

// JSON пишет успешный ответ.
func JSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	if payload == nil {
		return
	}
	if err := json.NewEncoder(w).Encode(payload); err != nil {
		// Заголовки уже ушли, менять статус поздно — только логируем.
		log.Printf("[error] не удалось записать JSON-ответ: %v", err)
	}
}

// Error пишет ошибку в формате ErrorBody.
func Error(w http.ResponseWriter, status int, code, message string) {
	JSON(w, status, ErrorBody{Error: ErrorDetail{Code: code, Message: message}})
}

// DecodeJSON читает тело запроса с ограничением размера и запретом
// неизвестных полей, чтобы опечатка в клиенте не проходила молча.
func DecodeJSON(w http.ResponseWriter, r *http.Request, dst any) error {
	r.Body = http.MaxBytesReader(w, r.Body, 1<<20) // 1 MiB

	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()

	return dec.Decode(dst)
}
