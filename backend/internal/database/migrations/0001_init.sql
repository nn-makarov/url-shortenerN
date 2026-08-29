-- Пользователи.
CREATE TABLE IF NOT EXISTS users (
    id            BIGSERIAL PRIMARY KEY,
    email         TEXT        NOT NULL,
    password_hash TEXT        NOT NULL,
    created_at    TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at    TIMESTAMPTZ NOT NULL DEFAULT now()
);

-- Уникальность по нормализованному email: раньше User@x.com и user@x.com
-- считались разными аккаунтами.
CREATE UNIQUE INDEX IF NOT EXISTS users_email_lower_key ON users (lower(email));

-- Ссылки.
CREATE TABLE IF NOT EXISTS links (
    id                 BIGSERIAL PRIMARY KEY,
    user_id            BIGINT       NOT NULL REFERENCES users (id) ON DELETE CASCADE,

    -- short_code расширен с VARCHAR(10) до VARCHAR(32): раньше кастомный алиас
    -- длиннее 10 символов падал с ошибкой value too long прямо в БД.
    short_code         VARCHAR(32)  NOT NULL,
    original_url       TEXT         NOT NULL,

    -- NULL, а не пустая строка. Иначе вторая ссылка без алиаса ловила
    -- duplicate key по UNIQUE-констрейнту.
    custom_alias       VARCHAR(32),
    description        VARCHAR(500),

    password_hash      TEXT,
    expires_at         TIMESTAMPTZ,
    is_active          BOOLEAN      NOT NULL DEFAULT TRUE,

    created_at         TIMESTAMPTZ  NOT NULL DEFAULT now(),
    updated_at         TIMESTAMPTZ  NOT NULL DEFAULT now(),
    last_accessed_at   TIMESTAMPTZ,

    click_count        BIGINT       NOT NULL DEFAULT 0,
    unique_click_count BIGINT       NOT NULL DEFAULT 0
);

CREATE UNIQUE INDEX IF NOT EXISTS links_short_code_key   ON links (short_code);
CREATE UNIQUE INDEX IF NOT EXISTS links_custom_alias_key ON links (custom_alias) WHERE custom_alias IS NOT NULL;
CREATE INDEX IF NOT EXISTS links_user_id_created_at_idx  ON links (user_id, created_at DESC);

-- Клики.
CREATE TABLE IF NOT EXISTS clicks (
    id               BIGSERIAL PRIMARY KEY,
    link_id          BIGINT       NOT NULL REFERENCES links (id) ON DELETE CASCADE,
    user_agent       VARCHAR(512) NOT NULL DEFAULT '',
    referrer         VARCHAR(512) NOT NULL DEFAULT '',
    ip_address       VARCHAR(45)  NOT NULL DEFAULT '',
    country          VARCHAR(100) NOT NULL DEFAULT '',
    city             VARCHAR(100) NOT NULL DEFAULT '',
    device_type      VARCHAR(50)  NOT NULL DEFAULT '',
    browser          VARCHAR(100) NOT NULL DEFAULT '',
    operating_system VARCHAR(100) NOT NULL DEFAULT '',
    clicked_at       TIMESTAMPTZ  NOT NULL DEFAULT now()
);

CREATE INDEX IF NOT EXISTS clicks_link_id_clicked_at_idx ON clicks (link_id, clicked_at DESC);
-- Нужен для дешёвой проверки "этот IP уже кликал по этой ссылке".
CREATE INDEX IF NOT EXISTS clicks_link_id_ip_idx         ON clicks (link_id, ip_address);
