# API

Базовый адрес: `http://localhost:8080`

Все ответы — JSON, кроме публичного перехода по ссылке: он отдаёт
редирект или HTML-страницу.

## Формат ошибок

Единый для всех эндпоинтов:

```json
{ "error": { "code": "validation_error", "message": "некорректные данные: некорректный email" } }
```

| Код | HTTP | Когда |
|---|---|---|
| `invalid_body` | 400 | Тело запроса не разобралось |
| `validation_error` | 400 | Данные не прошли проверку |
| `invalid_id` | 400 | Идентификатор в пути не число |
| `unauthorized` | 401 | Нет заголовка `Authorization` |
| `invalid_token` | 401 | Токен недействителен или истёк |
| `invalid_credentials` | 401 | Неверный email или пароль |
| `not_found` | 404 | Ссылка не найдена или принадлежит другому |
| `conflict` | 409 | Email или адрес уже заняты |
| `link_expired` | 410 | Срок действия ссылки истёк |
| `link_disabled` | 410 | Ссылка выключена владельцем |
| `rate_limited` | 429 | Превышен лимит запросов |
| `internal_error` | 500 | Внутренняя ошибка |

## Авторизация

Защищённые эндпоинты требуют заголовок:

```
Authorization: Bearer <token>
```

Токен живёт 24 часа, подписывается HS256.

---

## POST /api/auth/register

```json
{ "email": "me@example.com", "password": "supersecret1" }
```

Пароль — от 8 до 72 байт. Email приводится к нижнему регистру.

**201:**

```json
{ "id": 1, "email": "me@example.com", "token": "eyJhbGciOi..." }
```

## POST /api/auth/login

Тело то же. Ответ **200** той же формы.

Несуществующий email и неверный пароль дают одинаковый ответ —
чтобы нельзя было перебрать зарегистрированные адреса.

---

## POST /api/links

```json
{
  "original_url": "https://example.com/длинный/адрес",
  "custom_alias": "my-link",
  "description": "Заметка для себя",
  "password": "secret123",
  "expires_at": "2027-12-31T23:59:59Z"
}
```

Обязателен только `original_url`. Разрешены схемы `http` и `https`.
Свой адрес — от 3 до 32 символов из `a-z`, `0-9`, `-`, `_`;
системные слова (`api`, `health`, `admin`…) заняты.

**201:**

```json
{
  "id": 1,
  "user_id": 1,
  "short_code": "my-link",
  "short_url": "http://localhost:8080/my-link",
  "original_url": "https://example.com/длинный/адрес",
  "custom_alias": "my-link",
  "description": "Заметка для себя",
  "has_password": true,
  "expires_at": "2027-12-31T23:59:59Z",
  "is_active": true,
  "created_at": "2026-08-27T10:30:00Z",
  "updated_at": "2026-08-27T10:30:00Z",
  "click_count": 0,
  "unique_click_count": 0
}
```

Хеш пароля не возвращается никогда — только флаг `has_password`.

## GET /api/links?page=1&limit=20

`limit` ограничен сотней.

**200:**

```json
{ "data": [ /* ссылки */ ], "total": 45, "page": 1, "limit": 20, "has_more": true }
```

`total` — общее число ссылок пользователя, а не размер страницы.

## GET /api/links/{id}

**200** — объект ссылки. **404**, если ссылка чужая или не существует.

## PUT /api/links/{id}

```json
{ "description": "Новое описание", "is_active": false }
```

Оба поля необязательны, но хотя бы одно должно присутствовать.
Пустая строка в `description` очищает его.

**200** — обновлённая ссылка.

## DELETE /api/links/{id}

**204** без тела. Статистика удаляется каскадом.

## GET /api/links/{id}/analytics

**200:**

```json
{
  "link_id": 1,
  "short_code": "abc1234",
  "short_url": "http://localhost:8080/abc1234",
  "total_clicks": 245,
  "unique_clicks": 156,
  "by_day": [ { "date": "2026-08-27", "count": 25, "unique": 18 } ],
  "by_country": [],
  "by_device": [ { "device": "Desktop", "count": 150 } ],
  "by_browser": [ { "browser": "Chrome", "count": 180 } ],
  "top_referrers": [ { "referrer": "direct", "count": 100 } ]
}
```

Дни идут от новых к старым, максимум 30. Уникальность считается по IP.
`by_country` всегда пуст, пока не подключён провайдер GeoIP.

Статистика доступна и по истёкшей ссылке.

---

## GET /{short_code}

Публичный переход, авторизация не нужна.

| Ситуация | Ответ |
|---|---|
| Ссылка активна | 302 на `original_url`, `Cache-Control: no-store` |
| Стоит пароль | 401 и HTML-форма ввода |
| Не найдена | 404, HTML |
| Истекла или выключена | 410, HTML |

Отдаётся именно 302: постоянный редирект браузеры кешируют навсегда,
из-за чего переходы перестают доходить до сервера.

## POST /{short_code}

Отправка формы с паролем, поле `password` в `application/x-www-form-urlencoded`.
Верный пароль — 302 на целевой адрес, неверный — 401 и форма с ошибкой.

---

## GET /health

```json
{ "status": "ok" }
```

## Лимит запросов

По умолчанию 120 запросов в минуту с одного IP, для `/api/auth/*` — 15.
При превышении: 429 и заголовок `Retry-After`.
