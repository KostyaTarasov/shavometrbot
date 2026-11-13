CREATE TABLE saved_places (
    user_id BIGINT NOT NULL REFERENCES users(telegram_id) ON DELETE CASCADE,
    place_id BIGINT NOT NULL REFERENCES places(id) ON DELETE CASCADE,
    created_at TIMESTAMPTZ NOT NULL,
    PRIMARY KEY (user_id, place_id)
);

CREATE INDEX saved_places_user_created_idx ON saved_places (user_id, created_at DESC);
