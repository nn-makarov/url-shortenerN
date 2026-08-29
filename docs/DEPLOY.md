# Развёртывание на сервере

Схема: два поддомена. Веб-интерфейс на одном, короткие ссылки и API — на
другом. Правок в конфигурации nginx это не требует, и ссылки получаются
короче.

```
app.example.com  ->  контейнер frontend  ->  127.0.0.1:3000
go.example.com   ->  контейнер api       ->  127.0.0.1:8080
```

Короткая ссылка выглядит как `https://go.example.com/abc1234`.

## Что понадобится

- Сервер с Docker и плагином Compose
- Домен с доступом к DNS
- Открытые порты 80 и 443

## 1. DNS

Две A-записи на IP сервера:

```
app.example.com.  A  203.0.113.10
go.example.com.   A  203.0.113.10
```

Дождитесь, пока записи разойдутся, иначе Caddy не получит сертификат.
Проверить: `dig +short app.example.com`.

## 2. Код и настройки

```bash
git clone <репозиторий> url-shortener
cd url-shortener
make setup          # создаст .env со сгенерированным JWT_SECRET
```

Откройте `.env` и приведите к такому виду:

```
JWT_SECRET=<оставьте сгенерированный>
ENV=production
BASE_URL=https://go.example.com
CORS_ORIGINS=https://app.example.com
RATE_LIMIT_RPM=120

API_PORT=8080
FRONTEND_PORT=3000
POSTGRES_PORT=5432

POSTGRES_USER=postgres
POSTGRES_PASSWORD=<длинный случайный пароль>
POSTGRES_DB=url_shortener
```

Три вещи, которые важно не перепутать:

- `BASE_URL` — это адрес **коротких ссылок**, не интерфейса. Он
  подставляется в `short_url` и показывается в форме создания как
  префикс. Ошибётесь — ссылки будут генерироваться нерабочие.
- `ENV=production` включает жёсткую проверку `JWT_SECRET`: с пустым или
  слабым значением сервис не запустится и напишет причину.
- `POSTGRES_PASSWORD` поменяйте, даже несмотря на то что порт базы
  наружу не смотрит.

## 3. Запуск

```bash
docker compose up -d --build
docker compose ps
```

Ожидаемое состояние — три контейнера, `postgres` и `api` в `healthy`.
Миграции накатываются приложением при старте, вручную ничего выполнять
не нужно.

Порты 8080, 3000 и 5432 привязаны к `127.0.0.1` и снаружи недоступны —
так и задумано, наружу их выпускает Caddy.

## 4. Caddy

```bash
sudo apt install caddy
sudo cp Caddyfile.example /etc/caddy/Caddyfile
sudo nano /etc/caddy/Caddyfile     # заменить example.com на свой домен
sudo systemctl reload caddy
```

Сертификаты Caddy получит сам при первом обращении. Если что-то пошло не
так — `sudo journalctl -u caddy -n 50`.

## 5. Проверка

```bash
curl https://go.example.com/health          # {"status":"ok"}
curl -I https://app.example.com             # 200, text/html
```

Дальше вручную: зарегистрироваться на `https://app.example.com`, создать
ссылку, перейти по ней, посмотреть статистику. В форме создания рядом с
полем короткого кода должно быть написано `go.example.com/` — если там
пусто или другой адрес, значит `BASE_URL` задан неверно или образ
собирался до правки `.env`.

## 6. Бэкапы

Данные лежат в томе `postgres_data`. Снимать так:

```bash
docker compose exec -T postgres \
  pg_dump -U postgres url_shortener | gzip > backup-$(date +%F).sql.gz
```

В cron ежедневно:

```
0 3 * * * cd /path/to/url-shortener && docker compose exec -T postgres pg_dump -U postgres url_shortener | gzip > /var/backups/url-shortener-$(date +\%F).sql.gz
```

Восстановление:

```bash
gunzip -c backup-2026-08-28.sql.gz | \
  docker compose exec -T postgres psql -U postgres url_shortener
```

## 7. Обновление

```bash
git pull
docker compose up -d --build
```

Простой — несколько секунд, пока пересоздаются контейнеры. Новые
миграции применятся при старте автоматически.

## Если что-то не так

**Контейнер `api` перезапускается по кругу.** Смотрите
`docker compose logs api`. Чаще всего — `JWT_SECRET` не прошёл проверку
или база недоступна.

**Короткие ссылки открывают веб-интерфейс вместо перехода.**
`BASE_URL` указывает на домен фронтенда. Должен указывать на `go.`.

**Ссылки генерируются со старым адресом.** `BASE_URL` меняли после
сборки. Выполните `docker compose up -d --build`, чтобы префикс попал в
бандл фронтенда. Уже созданные ссылки продолжат работать: `short_url`
собирается при выдаче, а не хранится в базе.

**`port is already allocated`.** Порт занят другим сервисом. Поменяйте
`API_PORT` или `FRONTEND_PORT` в `.env` и поправьте адреса в
`/etc/caddy/Caddyfile`.

**Не забудьте:** `make clean` и `docker compose down -v` удаляют том с
базой. На сервере пользуйтесь `docker compose down`.
