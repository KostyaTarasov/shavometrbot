BEGIN;

ALTER TABLE users ADD COLUMN preferred_city_id BIGINT REFERENCES cities (id) ON DELETE SET NULL;

UPDATE user_dialogs SET step = '', target_id = 0, dish_name = ''
WHERE step IN ('place_where', 'place_name', 'confirm_place', 'confirm_city');

ALTER TABLE user_dialogs
    DROP COLUMN city_id,
    DROP COLUMN city_name,
    DROP COLUMN country_code,
    DROP COLUMN lat,
    DROP COLUMN lon,
    DROP COLUMN address,
    DROP COLUMN place_name,
    DROP COLUMN rate_place,
    DROP COLUMN last_lat,
    DROP COLUMN last_lon;

DROP TABLE user_cities;

COMMIT;
