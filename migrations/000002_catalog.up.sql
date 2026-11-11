CREATE TABLE countries (
    code           CHAR(2) PRIMARY KEY CHECK (code ~ '^[A-Z]{2}$'),
    name           TEXT NOT NULL CHECK (name <> ''),
    currency       CHAR(3) NOT NULL CHECK (currency ~ '^[A-Z]{3}$'),
    currency_minor SMALLINT NOT NULL CHECK (currency_minor BETWEEN 0 AND 3)
);

CREATE TABLE cities (
    id           BIGSERIAL PRIMARY KEY,
    osm_type     CHAR(1) NOT NULL CHECK (osm_type IN ('N', 'W', 'R')),
    osm_id       BIGINT NOT NULL CHECK (osm_id > 0),
    country_code CHAR(2) NOT NULL REFERENCES countries (code),
    name         TEXT NOT NULL CHECK (name <> ''),
    created_at   TIMESTAMPTZ NOT NULL,
    UNIQUE (osm_type, osm_id)
);
CREATE INDEX cities_country_idx ON cities (country_code);

CREATE TABLE places (
    id         BIGSERIAL PRIMARY KEY,
    city_id    BIGINT NOT NULL REFERENCES cities (id),
    name       TEXT NOT NULL CHECK (char_length(name) BETWEEN 1 AND 100),
    address    TEXT NOT NULL DEFAULT '' CHECK (char_length(address) <= 200),
    lat        DOUBLE PRECISION CHECK (lat BETWEEN -90 AND 90),
    lon        DOUBLE PRECISION CHECK (lon BETWEEN -180 AND 180),
    created_by BIGINT NOT NULL REFERENCES users (telegram_id),
    created_at TIMESTAMPTZ NOT NULL,
    hidden_at  TIMESTAMPTZ,
    CHECK ((lat IS NULL) = (lon IS NULL))
);
CREATE INDEX places_city_idx ON places (city_id) WHERE hidden_at IS NULL;
CREATE INDEX places_geo_idx ON places (lat, lon) WHERE hidden_at IS NULL AND lat IS NOT NULL;

CREATE TABLE dishes (
    id          BIGSERIAL PRIMARY KEY,
    place_id    BIGINT NOT NULL REFERENCES places (id),
    name        TEXT NOT NULL CHECK (char_length(name) BETWEEN 1 AND 100),
    price_minor BIGINT CHECK (price_minor > 0),
    currency    CHAR(3) CHECK (currency ~ '^[A-Z]{3}$'),
    created_by  BIGINT NOT NULL REFERENCES users (telegram_id),
    created_at  TIMESTAMPTZ NOT NULL,
    hidden_at   TIMESTAMPTZ,
    CHECK ((price_minor IS NULL) = (currency IS NULL))
);
CREATE UNIQUE INDEX dishes_place_name_idx ON dishes (place_id, lower(name)) WHERE hidden_at IS NULL;

CREATE TABLE place_ratings (
    place_id   BIGINT NOT NULL REFERENCES places (id),
    user_id    BIGINT NOT NULL REFERENCES users (telegram_id),
    score      SMALLINT NOT NULL CHECK (score BETWEEN 10 AND 50),
    created_at TIMESTAMPTZ NOT NULL,
    updated_at TIMESTAMPTZ NOT NULL,
    PRIMARY KEY (place_id, user_id)
);
CREATE INDEX place_ratings_user_idx ON place_ratings (user_id);

CREATE TABLE dish_ratings (
    dish_id    BIGINT NOT NULL REFERENCES dishes (id),
    user_id    BIGINT NOT NULL REFERENCES users (telegram_id),
    score      SMALLINT NOT NULL CHECK (score BETWEEN 10 AND 50),
    created_at TIMESTAMPTZ NOT NULL,
    updated_at TIMESTAMPTZ NOT NULL,
    PRIMARY KEY (dish_id, user_id)
);
CREATE INDEX dish_ratings_user_idx ON dish_ratings (user_id);
