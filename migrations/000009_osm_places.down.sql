DROP INDEX IF EXISTS places_osm_idx;

ALTER TABLE places
    DROP COLUMN IF EXISTS osm_id,
    DROP COLUMN IF EXISTS osm_type;
