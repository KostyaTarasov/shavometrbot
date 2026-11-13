ALTER TABLE places ADD COLUMN merged_into BIGINT REFERENCES places (id) CHECK (merged_into <> id);
