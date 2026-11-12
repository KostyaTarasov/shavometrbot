CREATE TABLE user_cities (
    user_id    BIGINT NOT NULL REFERENCES users (telegram_id) ON DELETE CASCADE,
    city_id    BIGINT NOT NULL REFERENCES cities (id) ON DELETE CASCADE,
    visited_at TIMESTAMPTZ NOT NULL,
    PRIMARY KEY (user_id, city_id)
);

CREATE TABLE reports (
    id          BIGSERIAL PRIMARY KEY,
    user_id     BIGINT NOT NULL REFERENCES users (telegram_id) ON DELETE CASCADE,
    target_kind TEXT NOT NULL CHECK (target_kind IN ('place', 'dish')),
    target_id   BIGINT NOT NULL CHECK (target_id > 0),
    created_at  TIMESTAMPTZ NOT NULL,
    UNIQUE (user_id, target_kind, target_id)
);
