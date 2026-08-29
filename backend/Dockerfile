# ---- сборка ----
FROM golang:1.23-alpine AS builder

WORKDIR /src

# Слой с зависимостями кешируется отдельно от исходников.
COPY go.mod go.sum ./
RUN go mod download

COPY . .

# CGO не нужен: lib/pq — чистый Go, бинарник получается статическим.
RUN CGO_ENABLED=0 GOOS=linux go build -ldflags="-s -w" -o /out/api ./cmd/api

# ---- запуск ----
FROM alpine:3.20

# Сертификаты нужны для исходящих HTTPS-запросов.
RUN apk add --no-cache ca-certificates wget \
    && adduser -D -u 10001 appuser

COPY --from=builder /out/api /usr/local/bin/api

# Контейнер не работает от root.
USER appuser

EXPOSE 8080

HEALTHCHECK --interval=15s --timeout=3s --start-period=10s --retries=5 \
    CMD wget -qO- http://127.0.0.1:8080/health || exit 1

ENTRYPOINT ["/usr/local/bin/api"]
