# Сокращатель ссылок

Сервис коротких ссылок со статистикой переходов. Go + PostgreSQL на бэкенде, React + Vite на фронте.

Это переработанная версия проекта: исправлены ошибки, найденные при код-ревью.
Полный список — в [`docs/REVIEW-FIXES.md`](docs/REVIEW-FIXES.md).

---

## Быстрый старт

### Через Docker (рекомендуется)

```bash
cp .env.example .env
# впишите JWT_SECRET — сгенерировать можно так:
openssl rand -base64 48

docker compose up -d --build
```

Или одной командой — `make up` сам создаст `.env` со свежим секретом.

- Интерфейс: <http://localhost:3000>
- API: <http://localhost:8080/health>

Схема базы накатывается приложением при старте, отдельных команд не нужно.

### Локально, без Docker

Нужны Go 1.22+, Node.js 18+ и запущенный PostgreSQL 15+.

```bash
# 1. База
createdb url_shortener

# 2. Бэкенд
cd backend
cp .env.example .env
go run ./cmd/api          # поднимется на :8080

# 3. Фронтенд (во втором терминале)
cd frontend
npm install
npm run dev               # поднимется на :3000
```

В режиме разработки Vite проксирует `/api` на `localhost:8080`, поэтому
`VITE_API_URL` можно не задавать.

---

## Как проверить, что всё работает

```bash
# Регистрация
curl -X POST http://localhost:8080/api/auth/register \
  -H 'Content-Type: application/json' \
  -d '{"email":"me@example.com","password":"supersecret1"}'

# Создание ссылки (подставьте токен из ответа выше)
curl -X POST http://localhost:8080/api/links \
  -H "Authorization: Bearer $TOKEN" \
  -H 'Content-Type: application/json' \
  -d '{"original_url":"https://go.dev","custom_alias":"godev"}'

# Переход — вернётся 302
curl -i http://localhost:8080/godev

# Статистика
curl http://localhost:8080/api/links/1/analytics -H "Authorization: Bearer $TOKEN"
```

Тесты:

```bash
make test          # go test ./...
make test-cover    # с отчётом о покрытии
make lint          # go vet + gofmt
```

---

## Что умеет

- Регистрация и вход по JWT, пароли под bcrypt
- Короткие ссылки со случайным кодом или своим адресом
- Пароль на переход, срок действия, включение и выключение ссылки
- Статистика: переходы по дням, устройства, браузеры, источники, уникальные посетители
- Ограничение частоты запросов по IP

**Чего пока нет:** QR-кодов, выгрузки в CSV, определения страны по IP,
тёмной темы. В прошлой версии README они были отмечены как готовые —
на самом деле их не существовало.

Определение страны требует внешней базы GeoIP: поля `country` и `city`
в таблице `clicks` есть, но всегда пустые. Подключение провайдера —
единственное, что нужно, чтобы блок «Страны» заработал.

---

## Конфигурация

Всё читается из окружения. Полный список — в `.env.example`.

| Переменная | По умолчанию | Что делает |
|---|---|---|
| `DATABASE_URL` | `postgres://postgres:postgres@localhost:5432/url_shortener?sslmode=disable` | Подключение к БД |
| `PORT` | `8080` | Порт API |
| `ENV` | `development` | `production` включает строгие проверки |
| `JWT_SECRET` | — | Ключ подписи токенов |
| `BASE_URL` | `http://localhost:8080` | Адрес в поле `short_url` |
| `CORS_ORIGINS` | `http://localhost:3000,http://localhost:5173` | Разрешённые источники, через запятую |
| `RATE_LIMIT_RPM` | `120` | Запросов в минуту с одного IP |

При `ENV=production` сервис **не запустится**, если `JWT_SECRET` пуст,
короче 32 символов или совпадает с известным значением по умолчанию.
Раньше такой ключ был зашит в код: любой, у кого есть доступ к репозиторию,
мог подписать себе токен с чужим `user_id`.

---

## Структура

```
backend/
  cmd/api/              точка входа: конфиг, миграции, сервер
  internal/
    config/             чтение и валидация окружения
    database/           пул соединений и встроенные миграции
    handler/            HTTP: разбор запроса, коды ответов, сборка роутера
    httpx/              единый формат JSON-ответов и ошибок
    middleware/         авторизация, CORS, ограничение частоты
    models/             структуры и правила валидации
    repository/         SQL-запросы
    service/            бизнес-логика
frontend/
  src/pages/            экраны
  src/services/api.js   HTTP-клиент
  src/context/          состояние авторизации
docs/                   контракт API, схема БД, разбор правок
```

Зависимости идут в одну сторону: `handler → service → repository → БД`.
Слой ниже не знает о том, что лежит выше.

---

## Безопасность

Что сделано:

- `JWT_SECRET` обязателен в проде, алгоритм подписи зафиксирован как HS256
- bcrypt для паролей пользователей и паролей на ссылки
- Все запросы параметризованы, конкатенации SQL нет
- Владелец проверяется в самом `WHERE`, а не отдельным запросом
- CORS по белому списку вместо `*`
- Ограничение частоты запросов; для `/api/auth/*` лимит в 8 раз строже
- Короткие коды из `crypto/rand` — перебрать чужие ссылки нельзя
- Разрешены только схемы `http` и `https`
- Таймауты сервера и корректное завершение работы

О чём стоит знать:

- Токен хранится в `localStorage` и доступен из JavaScript. Для сервиса
  с публичной раздачей ссылок практичнее httpOnly-cookie с CSRF-защитой.
- В `clicks` пишется полный IP. Для сервиса с пользователями из ЕС
  его стоит хешировать или обрезать до подсети.
- Сокращатель по своей природе редиректит на произвольный адрес.
  Проверка схемы отсекает `javascript:` и `data:`, но от ссылок на
  вредоносные сайты защищает только чёрный список — его здесь нет.

---

## Как развёрнут этот экземпляр

Учебный проект, поэтому схема упрощённая. Здесь описано фактическое
состояние — оно отличается от «правильного» варианта в
[`docs/DEPLOY.md`](docs/DEPLOY.md).

**Один хост, один порт 80.** На сервере уже стоял nginx, поэтому Caddy не
ставился. Конфиг лежит в [`deploy/nginx-url-shortener.conf`](deploy/nginx-url-shortener.conf),
на сервере он копируется в `/etc/nginx/sites-available/url-shortener`.
Интерфейс, API и короткие ссылки живут на одном адресе; маршруты SPA в
конфиге перечислены явно, всё остальное подходящей длины уходит на
бэкенд как короткий код.

**Без домена и без TLS.** Доступ по IP, трафик не шифруется — пароли и
токены идут открытым текстом. Для пета приемлемо, для чего-то серьёзного
нет. Появится домен — впишите его в `server_name` и получите сертификат
через `certbot --nginx`.

**Порты контейнеров закрыты снаружи.** `api` и `frontend` слушают только
`127.0.0.1`, до них ходит nginx. У `postgres` публикации нет вовсе:
на сервере 5432 занят системным PostgreSQL от соседнего проекта, а
контейнерам порт на хосте и не нужен — они общаются по внутренней сети.

**Swap обязателен.** На машине 961 МБ памяти и несколько проектов рядом.
Без swap сборка Go валит сервер по OOM. Двух гигабайт хватает: при сборке
расходуется около 110 МБ.

```bash
fallocate -l 2G /swapfile && chmod 600 /swapfile
mkswap /swapfile && swapon /swapfile
echo '/swapfile none swap sw 0 0' >> /etc/fstab
```

**Compose ставится отдельно.** В репозиториях Ubuntu лежит устаревший
`docker-compose` v1; нужен плагин v2:

```bash
mkdir -p /usr/local/lib/docker/cli-plugins
curl -SL https://github.com/docker/compose/releases/latest/download/docker-compose-linux-x86_64 \
  -o /usr/local/lib/docker/cli-plugins/docker-compose
chmod +x /usr/local/lib/docker/cli-plugins/docker-compose
```

### Обновление

```bash
cd /opt/url-shortener
git pull
docker compose up -d --build
```

`--build` обязателен: адрес из `BASE_URL` зашивается в бандл фронтенда во
время сборки, без пересборки префикс в форме останется старым.

---

## Документация

- [`docs/API.md`](docs/API.md) — эндпоинты, форматы, коды ошибок
- [`docs/DEPLOY.md`](docs/DEPLOY.md) — развёртывание на сервере
- [`docs/DATABASE.md`](docs/DATABASE.md) — схема и индексы
- [`docs/REVIEW-FIXES.md`](docs/REVIEW-FIXES.md) — что было сломано и как починено

## Лицензия

MIT
