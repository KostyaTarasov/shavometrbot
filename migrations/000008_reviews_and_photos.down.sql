ALTER TABLE dish_ratings
    DROP COLUMN IF EXISTS media_hidden_at,
    DROP COLUMN IF EXISTS photo_file_id,
    DROP COLUMN IF EXISTS review;

ALTER TABLE place_ratings
    DROP COLUMN IF EXISTS media_hidden_at,
    DROP COLUMN IF EXISTS photo_file_id,
    DROP COLUMN IF EXISTS review;
