# Схема базы данных

PostgreSQL 15+. Схема накатывается приложением при старте из
`backend/internal/database/migrations/`, версии пишутся в `schema_migrations`.
Отдельных команд запускать не нужно.

## users

| Колонка | Тип | Примечание |
|---|---|---|
| `id` | `BIGSERIAL` | Первичный ключ |
| `email` | `TEXT` | Хранится в нижнем регистре |
| `password_hash` | `TEXT` | bcrypt |
| `created_at` | `TIMESTAMPTZ` | |
| `updated_at` | `TIMESTAMPTZ` | |

Уникальный индекс по `lower(email)`: раньше `User@x.com` и `user@x.com`
были разными аккаунтами.

## links

| Колонка | Тип | Примечание |
|---|---|---|
| `id` | `BIGSERIAL` | |
| `user_id` | `BIGINT` | → `users(id)`, каскадное удаление |
| `short_code` | `VARCHAR(32)` | Уникален. Было `VARCHAR(10)` — свой адрес длиннее ломал вставку |
| `original_url` | `TEXT` | |
| `custom_alias` | `VARCHAR(32)` | `NULL`, если адрес сгенерирован |
| `description` | `VARCHAR(500)` | |
| `password_hash` | `TEXT` | `NULL`, если пароля нет |
| `expires_at` | `TIMESTAMPTZ` | |
| `is_active` | `BOOLEAN` | |
| `last_accessed_at` | `TIMESTAMPTZ` | |
| `click_count` | `BIGINT` | |
| `unique_click_count` | `BIGINT` | По числу разных IP |

Уникальность `custom_alias` — частичным индексом `WHERE custom_alias IS NOT NULL`.
Это ключевая правка: код писал в колонку пустую строку вместо `NULL`,
и вторая ссылка без своего адреса падала с `duplicate key`.

Индексы: `links_short_code_key`, `links_custom_alias_key`,
`links_user_id_created_at_idx` — последний закрывает основной запрос
списка (фильтр по владельцу + сортировка по дате).

## clicks

| Колонка | Тип |
|---|---|
| `id` | `BIGSERIAL` |
| `link_id` | `BIGINT` → `links(id)`, каскад |
| `user_agent` | `VARCHAR(512)` |
| `referrer` | `VARCHAR(512)` |
| `ip_address` | `VARCHAR(45)` |
| `country`, `city` | `VARCHAR(100)` |
| `device_type` | `VARCHAR(50)` |
| `browser`, `operating_system` | `VARCHAR(100)` |
| `clicked_at` | `TIMESTAMPTZ` |

Все текстовые поля `NOT NULL DEFAULT ''` — так запросы статистики
обходятся без `COALESCE`, а скан не падает на `NULL`.

Индексы: `clicks_link_id_clicked_at_idx` для выборки по дням,
`clicks_link_id_ip_idx` для проверки «этот IP уже переходил».

`country` и `city` остаются пустыми, пока не подключён провайдер GeoIP.

## Согласованность счётчиков

Запись клика и обновление `click_count` / `unique_click_count` идут
одной транзакцией. Раньше это были два независимых запроса из разных
слоёв, и при сбое между ними счётчики расходились с фактическими данными.
`unique_click_count` не обновлялся вовсе и всегда был нулём.

Уникальность проверяется **до** вставки — иначе новая строка посчитала бы
саму себя как «этот IP уже был».

## Как посмотреть данные

```bash
docker compose exec postgres psql -U postgres -d url_shortener

\dt                                        -- таблицы
SELECT version FROM schema_migrations;     -- применённые миграции
SELECT short_code, click_count, unique_click_count FROM links;
```
