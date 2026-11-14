CREATE TABLE rating_reminders (
    user_id BIGINT NOT NULL REFERENCES users(telegram_id) ON DELETE CASCADE,
    place_id BIGINT NOT NULL REFERENCES places(id) ON DELETE CASCADE,
    due_at TIMESTAMPTZ NOT NULL,
    PRIMARY KEY (user_id, place_id)
);

CREATE INDEX rating_reminders_due_idx ON rating_reminders (due_at);
