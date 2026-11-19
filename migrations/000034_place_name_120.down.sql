ALTER TABLE places DROP CONSTRAINT places_name_check;
ALTER TABLE places ADD CONSTRAINT places_name_check CHECK (char_length(name) BETWEEN 1 AND 100);
