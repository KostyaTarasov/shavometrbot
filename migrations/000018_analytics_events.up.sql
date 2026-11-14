CREATE TABLE analytics_events (
    id         BIGSERIAL PRIMARY KEY,
    user_id    BIGINT NOT NULL,
    event      TEXT NOT NULL CHECK (event <> ''),
    detail     TEXT NOT NULL DEFAULT '',
    flag       BOOLEAN NOT NULL DEFAULT FALSE,
    created_at TIMESTAMPTZ NOT NULL
);

CREATE INDEX analytics_events_created_idx ON analytics_events (created_at, event);
