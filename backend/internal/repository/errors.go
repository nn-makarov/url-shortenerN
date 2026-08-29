package repository

import (
	"errors"

	"github.com/lib/pq"
)

// Типизированные ошибки: слой сервиса решает по ним, какой HTTP-код вернуть,
// вместо того чтобы сравнивать строки или отдавать всё как 400/404.
var (
	ErrNotFound = errors.New("запись не найдена")
	ErrConflict = errors.New("запись уже существует")
)

// isUniqueViolation распознаёт код 23505 (unique_violation) от Postgres.
// Раньше любая ошибка INSERT в users превращалась в "Email already exists",
// маскируя реальные проблемы вроде обрыва соединения с БД.
func isUniqueViolation(err error) bool {
	var pqErr *pq.Error
	if errors.As(err, &pqErr) {
		return pqErr.Code == "23505"
	}
	return false
}
