ALTER TABLE place_ratings
    ADD COLUMN review TEXT NOT NULL DEFAULT '' CHECK (char_length(review) <= 300),
    ADD COLUMN photo_file_id TEXT NOT NULL DEFAULT '',
    ADD COLUMN media_hidden_at TIMESTAMPTZ;

ALTER TABLE dish_ratings
    ADD COLUMN review TEXT NOT NULL DEFAULT '' CHECK (char_length(review) <= 300),
    ADD COLUMN photo_file_id TEXT NOT NULL DEFAULT '',
    ADD COLUMN media_hidden_at TIMESTAMPTZ;
