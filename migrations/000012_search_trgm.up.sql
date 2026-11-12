CREATE EXTENSION IF NOT EXISTS pg_trgm;

CREATE INDEX places_name_trgm_idx ON places USING GIN (name gin_trgm_ops) WHERE hidden_at IS NULL;
CREATE INDEX dishes_name_trgm_idx ON dishes USING GIN (name gin_trgm_ops) WHERE hidden_at IS NULL;
