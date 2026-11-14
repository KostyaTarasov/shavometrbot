BEGIN;

ALTER TABLE places DROP COLUMN osm_aliases;
ALTER TABLE cities DROP COLUMN osm_aliases;

COMMIT;
