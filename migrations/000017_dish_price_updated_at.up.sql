ALTER TABLE dishes
    ADD COLUMN price_updated_at TIMESTAMPTZ,
    ADD COLUMN price_updated_by BIGINT REFERENCES users (telegram_id);

UPDATE dishes
SET price_updated_at = created_at,
    price_updated_by = created_by
WHERE price_minor IS NOT NULL;
