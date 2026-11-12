ALTER TABLE users ADD COLUMN acquisition_source TEXT NOT NULL DEFAULT '';

CREATE TABLE user_activity (
    day         DATE NOT NULL,
    telegram_id BIGINT NOT NULL REFERENCES users (telegram_id) ON DELETE CASCADE,
    PRIMARY KEY (day, telegram_id)
);
