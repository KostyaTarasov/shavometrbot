CREATE TABLE user_dialogs (
    user_id      BIGINT PRIMARY KEY REFERENCES users (telegram_id) ON DELETE CASCADE,
    step         TEXT NOT NULL DEFAULT '',
    city_id      BIGINT NOT NULL DEFAULT 0,
    city_name    TEXT NOT NULL DEFAULT '',
    country_code TEXT NOT NULL DEFAULT '',
    lat          DOUBLE PRECISION,
    lon          DOUBLE PRECISION,
    address      TEXT NOT NULL DEFAULT '',
    target_id    BIGINT NOT NULL DEFAULT 0,
    dish_name    TEXT NOT NULL DEFAULT '',
    rate_place   BOOLEAN NOT NULL DEFAULT FALSE,
    last_lat     DOUBLE PRECISION,
    last_lon     DOUBLE PRECISION,
    updated_at   TIMESTAMPTZ NOT NULL
);
