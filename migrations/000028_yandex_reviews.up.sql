ALTER TABLE places
    ADD COLUMN yandex_reviews_url TEXT NOT NULL DEFAULT '',
    ADD COLUMN yandex_reviews_updated_by BIGINT REFERENCES users (telegram_id) ON DELETE SET NULL;
