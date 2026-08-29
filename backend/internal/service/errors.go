package service

import "errors"

// Ошибки уровня сервиса. Хендлеры мапят их в HTTP-коды через errors.Is,
// а не по тексту сообщения.
var (
	ErrNotFound         = errors.New("не найдено")
	ErrConflict         = errors.New("уже существует")
	ErrValidation       = errors.New("некорректные данные")
	ErrInvalidLogin     = errors.New("неверный email или пароль")
	ErrLinkExpired      = errors.New("срок действия ссылки истёк")
	ErrLinkDisabled     = errors.New("ссылка отключена")
	ErrPasswordRequired = errors.New("для перехода нужен пароль")
	ErrWrongPassword    = errors.New("неверный пароль")
	ErrNothingToUpdate  = errors.New("не передано ни одного поля для обновления")
)
