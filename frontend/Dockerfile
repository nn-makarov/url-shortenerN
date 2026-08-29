# ---- сборка ----
FROM node:20-alpine AS builder

WORKDIR /app

COPY package*.json ./
RUN npm ci || npm install

COPY . .

# Адрес API попадает в бандл на этапе сборки.
ARG VITE_API_URL=""
ENV VITE_API_URL=$VITE_API_URL

ARG VITE_SHORT_BASE_URL=""
ENV VITE_SHORT_BASE_URL=$VITE_SHORT_BASE_URL
RUN npm run build

# ---- раздача ----
FROM nginx:1.27-alpine

COPY nginx.conf /etc/nginx/conf.d/default.conf
COPY --from=builder /app/dist /usr/share/nginx/html

EXPOSE 80

HEALTHCHECK --interval=15s --timeout=3s --retries=5 \
    CMD wget -qO- http://127.0.0.1/ >/dev/null || exit 1
