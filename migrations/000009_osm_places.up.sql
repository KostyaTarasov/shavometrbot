ALTER TABLE places
    ADD COLUMN osm_type CHAR(1) CHECK (osm_type IN ('N', 'W', 'R')),
    ADD COLUMN osm_id BIGINT CHECK (osm_id > 0),
    ADD CHECK ((osm_type IS NULL) = (osm_id IS NULL));

CREATE UNIQUE INDEX places_osm_idx ON places (osm_type, osm_id) WHERE osm_id IS NOT NULL;
