ALTER TABLE dishes
    DROP COLUMN IF EXISTS price_updated_by,
    DROP COLUMN IF EXISTS price_updated_at;
