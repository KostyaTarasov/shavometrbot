package postgres

import (
	"context"
	"errors"
	"fmt"
	"math"
	"strings"
	"time"

	"github.com/KostyaTarasov/shavometrbot/internal/domain"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

const nearbyPointFilter = `p.lat BETWEEN $1 - $3 AND $1 + $3
	AND (p.lon BETWEEN $2 - $4 AND $2 + $4
		OR ($2 - $4 <= -180 AND p.lon BETWEEN $2 - $4 + 360 AND 180)
		OR ($2 + $4 >= 180 AND p.lon BETWEEN -180 AND $2 + $4 - 360))`

const placeColumns = `p.id, p.city_id, c.name, p.name, coalesce(p.osm_aliases, '{}'), p.address, p.lat, p.lon, coalesce(p.osm_id, 0),
	p.osm_shawarma_tagged, coalesce(round(avg(r.score))::int, 0), count(r.score), min(r.created_at), max(r.updated_at),
	p.yandex_reviews_url, p.created_by`

const dishColumns = `d.id, d.place_id, d.created_by, p.name, coalesce(p.osm_aliases, '{}'), p.city_id, c.name, d.name, d.price_minor, d.currency,
	coalesce(co.currency_minor, 2), d.price_updated_at, coalesce(round(avg(r.score))::int, 0), count(r.score), max(r.updated_at)`

const placeJoins = `FROM places p
	JOIN cities c ON c.id = p.city_id
	LEFT JOIN place_ratings r ON r.place_id = p.id`

const unconfirmedPlace = `coalesce(p.osm_id, 0) > 0 AND NOT p.osm_shawarma_tagged AND count(r.score) = 0`

const visiblePlaceID = `p.id = COALESCE((SELECT merged_into FROM places WHERE id = $1), $1) AND p.hidden_at IS NULL`

func bayesianOrder(weightParam, scoreParam int) string {
	return fmt.Sprintf("(coalesce(sum(r.score), 0) + $%d::bigint * $%d::bigint)::numeric / GREATEST(count(r.score) + $%d::bigint, 1) DESC",
		weightParam, scoreParam, weightParam)
}

func (s *Store) UpsertCity(ctx context.Context, gc domain.GeoCity, now time.Time) (domain.City, error) {
	c := domain.City{Name: gc.Name, CountryCode: gc.CountryCode}
	err := s.pool.QueryRow(ctx, `INSERT INTO cities (osm_type, osm_id, country_code, name, created_at, osm_aliases)
		VALUES ($1, $2, $3, $4, $5, coalesce($6::text[], '{}'))
		ON CONFLICT (osm_type, osm_id) DO UPDATE SET name = EXCLUDED.name, osm_aliases = EXCLUDED.osm_aliases
		RETURNING id`, gc.OSMType, gc.OSMID, gc.CountryCode, gc.Name, now, gc.Aliases).Scan(&c.ID)
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == "23503" {
		return domain.City{}, fmt.Errorf("%w: %s", domain.ErrUnsupportedCountry, gc.CountryCode)
	}
	if err != nil {
		return domain.City{}, fmt.Errorf("сохранение города OSM: %w", err)
	}
	return c, nil
}

func (s *Store) City(ctx context.Context, id int64) (domain.City, error) {
	c := domain.City{ID: id}
	err := s.pool.QueryRow(ctx, `SELECT name, country_code, EXISTS (
		SELECT 1 FROM places WHERE city_id = $1 AND hidden_at IS NULL AND lat IS NOT NULL
	) FROM cities WHERE id = $1`, id).Scan(&c.Name, &c.CountryCode, &c.HasMapPlaces)
	return c, notFound(err)
}

func (s *Store) PlaceCountry(ctx context.Context, placeID int64) (domain.Country, error) {
	var c domain.Country
	err := s.pool.QueryRow(ctx, `SELECT co.code, co.name, co.currency, co.currency_minor
		FROM places p JOIN cities ci ON ci.id = p.city_id JOIN countries co ON co.code = ci.country_code
		WHERE p.id = $1`, placeID).Scan(&c.Code, &c.Name, &c.Currency, &c.Digits)
	return c, notFound(err)
}

func (s *Store) AddPlace(ctx context.Context, p domain.Place, userID int64, now time.Time) (int64, error) {
	var lat, lon *float64
	if p.Point != nil {
		lat, lon = &p.Point.Lat, &p.Point.Lon
	}
	var id int64
	err := s.pool.QueryRow(ctx, `INSERT INTO places (city_id, name, osm_aliases, address, lat, lon, created_by, created_at)
		VALUES ($1, $2, coalesce($3::text[], '{}'), $4, $5, $6, $7, $8) RETURNING id`,
		p.CityID, p.Name, p.Aliases, p.Address, lat, lon, userID, now).Scan(&id)
	return id, err
}

func (s *Store) UpsertOSMPlace(ctx context.Context, cityID int64, item domain.OSMPlace, now time.Time) (bool, error) {
	epoch := time.Unix(0, 0).UTC()
	if _, err := s.pool.Exec(ctx, `INSERT INTO users (telegram_id, username, first_name, created_at, last_seen_at)
		VALUES (0, 'openstreetmap', 'OpenStreetMap', $1, $1)
		ON CONFLICT (telegram_id) DO NOTHING`, epoch); err != nil {
		return false, fmt.Errorf("сохранение системного автора OSM: %w", err)
	}
	tag, err := s.pool.Exec(ctx, `INSERT INTO places (city_id, name, address, lat, lon, osm_type, osm_id, created_by, created_at, osm_aliases, osm_shawarma_tagged)
		VALUES ($1, $2, $3, $4, $5, $6, $7, 0, $8, coalesce($9::text[], '{}'), $10)
		ON CONFLICT (osm_type, osm_id) WHERE osm_id IS NOT NULL DO UPDATE SET
			name = EXCLUDED.name,
			osm_aliases = EXCLUDED.osm_aliases,
			osm_shawarma_tagged = EXCLUDED.osm_shawarma_tagged,
			address = CASE WHEN places.address = '' THEN EXCLUDED.address ELSE places.address END,
			lat = EXCLUDED.lat,
			lon = EXCLUDED.lon`,
		cityID, item.Name, item.Address, item.Point.Lat, item.Point.Lon, item.OSMType, item.OSMID, now, item.Aliases, item.ShawarmaTagged)
	if err != nil {
		return false, fmt.Errorf("сохранение заведения OSM: %w", err)
	}
	return tag.RowsAffected() > 0, nil
}

func (s *Store) Place(ctx context.Context, id int64) (domain.Place, error) {
	rows, err := s.pool.Query(ctx, `SELECT `+placeColumns+`, 0 `+placeJoins+`
		WHERE `+visiblePlaceID+` GROUP BY p.id, c.name`, id)
	if err != nil {
		return domain.Place{}, err
	}
	places, err := scanPlaces(rows)
	if err != nil {
		return domain.Place{}, err
	}
	if len(places) == 0 {
		return domain.Place{}, domain.ErrNotFound
	}
	return places[0], nil
}

func nearbyBounds(lat float64, radiusM int) (float64, float64) {
	angularRadius := float64(radiusM) / 6371000
	dLat := angularRadius * 180 / math.Pi
	if math.Abs(lat)+dLat >= 90 {
		return dLat, 180
	}
	ratio := math.Sin(angularRadius) / math.Cos(lat*math.Pi/180)
	return dLat, math.Asin(math.Min(ratio, 1)) * 180 / math.Pi
}

func (s *Store) Nearby(ctx context.Context, p domain.Point, radiusM int, prior domain.RankPrior, limit int) ([]domain.Place, error) {
	dLat, dLon := nearbyBounds(p.Lat, radiusM)
	rows, err := s.pool.Query(ctx, `SELECT `+placeColumns+`, round(d.m)::int `+placeJoins+`
		CROSS JOIN LATERAL (SELECT 6371000 * 2 * asin(sqrt(
			power(sin(radians(p.lat - $1) / 2), 2) +
			cos(radians($1)) * cos(radians(p.lat)) * power(sin(radians(p.lon - $2) / 2), 2)
		)) AS m) d
		WHERE p.hidden_at IS NULL AND `+nearbyPointFilter+`
			AND d.m <= $5
		GROUP BY p.id, c.name, d.m
		ORDER BY d.m ASC, count(r.score) = 0, `+bayesianOrder(7, 8)+`, count(r.score) DESC, p.name, p.id
		LIMIT $6`, p.Lat, p.Lon, dLat, dLon, radiusM, limit, prior.Weight, int64(prior.Score))
	if err != nil {
		return nil, err
	}
	return scanPlaces(rows)
}

func (s *Store) NearbyPlacesPage(ctx context.Context, p domain.Point, byRating, confirmedOnly bool, radiusM int, prior domain.RankPrior, offset, limit int) ([]domain.Place, int, error) {
	dLat, dLon := nearbyBounds(p.Lat, radiusM)
	rows, err := s.pool.Query(ctx, `SELECT `+placeColumns+`, round(d.m)::int, count(*) OVER() `+placeJoins+`
		CROSS JOIN LATERAL (SELECT 6371000 * 2 * asin(sqrt(
			power(sin(radians(p.lat - $1) / 2), 2) +
			cos(radians($1)) * cos(radians(p.lat)) * power(sin(radians(p.lon - $2) / 2), 2)
		)) AS m) d
		WHERE p.hidden_at IS NULL AND `+nearbyPointFilter+`
			AND d.m <= $5
		GROUP BY p.id, c.name, d.m
		HAVING NOT ($11 AND `+unconfirmedPlace+`)
		ORDER BY CASE WHEN NOT $6 THEN d.m END ASC NULLS LAST,
			count(r.score) = 0, `+bayesianOrder(9, 10)+`, count(r.score) DESC, d.m ASC, p.name, p.id
		LIMIT $7 OFFSET $8`, p.Lat, p.Lon, dLat, dLon, radiusM, byRating, limit, offset, prior.Weight, int64(prior.Score), confirmedOnly)
	if err != nil {
		return nil, 0, err
	}
	return scanPlacesPage(rows, true)
}

func (s *Store) NearbyDishesPage(ctx context.Context, p domain.Point, byRating bool, radiusM int, prior domain.RankPrior, offset, limit int) ([]domain.Dish, int, error) {
	dLat, dLon := nearbyBounds(p.Lat, radiusM)
	rows, err := s.pool.Query(ctx, `SELECT `+dishColumns+`,
			round(dist.m)::int, count(*) OVER()
		FROM dishes d
		JOIN places p ON p.id = d.place_id
		JOIN cities c ON c.id = p.city_id
		CROSS JOIN LATERAL (SELECT 6371000 * 2 * asin(sqrt(
			power(sin(radians(p.lat - $1) / 2), 2) +
			cos(radians($1)) * cos(radians(p.lat)) * power(sin(radians(p.lon - $2) / 2), 2)
		)) AS m) dist
		LEFT JOIN LATERAL (SELECT currency_minor FROM countries WHERE currency = d.currency LIMIT 1) co ON true
		LEFT JOIN dish_ratings r ON r.dish_id = d.id
		WHERE d.hidden_at IS NULL AND p.hidden_at IS NULL
			AND `+nearbyPointFilter+`
			AND dist.m <= $5
		GROUP BY d.id, p.name, p.osm_aliases, p.city_id, c.name, co.currency_minor, dist.m
		ORDER BY CASE WHEN NOT $6 THEN dist.m END ASC NULLS LAST,
			count(r.score) = 0, `+bayesianOrder(9, 10)+`, count(r.score) DESC, dist.m ASC, d.name, d.id
		LIMIT $7 OFFSET $8`, p.Lat, p.Lon, dLat, dLon, radiusM, byRating, limit, offset, prior.Weight, int64(prior.Score))
	if err != nil {
		return nil, 0, err
	}
	return scanDishesPage(rows, true)
}

func (s *Store) SimilarPlaces(ctx context.Context, cityID int64, name string, p *domain.Point, radiusM, limit int) ([]domain.Place, error) {
	pattern := ilikePattern(name)
	const nameMatch = `(lower(p.name) = lower($2) OR (char_length($2) >= 3 AND (p.name ILIKE $3 ESCAPE '\' OR (char_length(p.name) >= 3 AND strpos(lower($2), lower(p.name)) > 0) OR word_similarity($2, p.name) >= 0.45)))`
	if p == nil {
		rows, err := s.pool.Query(ctx, `SELECT `+placeColumns+`, 0 `+placeJoins+`
			WHERE p.city_id = $1 AND p.hidden_at IS NULL AND `+nameMatch+`
			GROUP BY p.id, c.name
			ORDER BY (lower(p.name) = lower($2)) DESC, word_similarity($2, p.name) DESC, count(r.score) DESC, p.name
			LIMIT $4`, cityID, name, pattern, limit)
		if err != nil {
			return nil, err
		}
		return scanPlaces(rows)
	}
	rows, err := s.pool.Query(ctx, `SELECT `+placeColumns+`, coalesce(round(d.m)::int, 0) `+placeJoins+`
		LEFT JOIN LATERAL (SELECT CASE WHEN p.lat IS NULL THEN NULL ELSE 6371000 * 2 * asin(sqrt(
			power(sin(radians(p.lat - $4) / 2), 2) +
			cos(radians($4)) * cos(radians(p.lat)) * power(sin(radians(p.lon - $5) / 2), 2)
		)) END AS m) d ON true
		WHERE p.city_id = $1 AND p.hidden_at IS NULL
			AND ((d.m IS NOT NULL AND d.m <= $6) OR `+nameMatch+`)
		GROUP BY p.id, c.name, d.m
		ORDER BY (d.m IS NOT NULL AND d.m <= $6) DESC, coalesce(d.m, 1e9) ASC, word_similarity($2, p.name) DESC, count(r.score) DESC, p.name
		LIMIT $7`, cityID, name, pattern, p.Lat, p.Lon, radiusM, limit)
	if err != nil {
		return nil, err
	}
	return scanPlaces(rows)
}

func (s *Store) TopPlaces(ctx context.Context, cityID int64, prior domain.RankPrior, limit int) ([]domain.Place, error) {
	rows, err := s.pool.Query(ctx, `SELECT `+placeColumns+`, 0 `+placeJoins+`
		WHERE p.city_id = $1 AND p.hidden_at IS NULL
		GROUP BY p.id, c.name
		ORDER BY count(r.score) = 0, `+bayesianOrder(3, 4)+`, count(r.score) DESC, p.name, p.id
		LIMIT $2`, cityID, limit, prior.Weight, int64(prior.Score))
	if err != nil {
		return nil, err
	}
	return scanPlaces(rows)
}

func (s *Store) CityMapPlaces(ctx context.Context, cityID int64, prior domain.RankPrior) ([]domain.Place, error) {
	rows, err := s.pool.Query(ctx, `SELECT `+placeColumns+`, 0 `+placeJoins+`
		WHERE p.city_id = $1 AND p.hidden_at IS NULL
		GROUP BY p.id, c.name
		ORDER BY (p.lat IS NOT NULL) DESC, count(r.score) = 0, `+bayesianOrder(2, 3)+`, count(r.score) DESC, p.name, p.id`,
		cityID, prior.Weight, int64(prior.Score))
	if err != nil {
		return nil, fmt.Errorf("заведения на карте города: %w", err)
	}
	return scanPlaces(rows)
}

func (s *Store) TopRatedPlaces(ctx context.Context, preferredCityID int64, prior domain.RankPrior, limit int) ([]domain.Place, error) {
	rows, err := s.pool.Query(ctx, `SELECT `+placeColumns+`, 0 `+placeJoins+`
		WHERE p.hidden_at IS NULL
		GROUP BY p.id, c.name
		ORDER BY (p.city_id = $1) DESC, count(r.score) = 0, `+bayesianOrder(3, 4)+`, count(r.score) DESC, p.name, p.id
		LIMIT $2`, preferredCityID, limit, prior.Weight, int64(prior.Score))
	if err != nil {
		return nil, err
	}
	return scanPlaces(rows)
}

func (s *Store) CityPlacesPage(ctx context.Context, cityID int64, byCount, confirmedOnly bool, prior domain.RankPrior, offset, limit int) ([]domain.Place, int, error) {
	rows, err := s.pool.Query(ctx, `SELECT `+placeColumns+`, 0, count(*) OVER() `+placeJoins+`
		WHERE p.city_id = $1 AND p.hidden_at IS NULL
		GROUP BY p.id, c.name
		HAVING NOT ($7 AND `+unconfirmedPlace+`)
		ORDER BY CASE WHEN $2 THEN count(r.score) ELSE 0 END DESC,
			count(r.score) = 0, `+bayesianOrder(5, 6)+`, count(r.score) DESC, p.name, p.id
		LIMIT $3 OFFSET $4`, cityID, byCount, limit, offset, prior.Weight, int64(prior.Score), confirmedOnly)
	if err != nil {
		return nil, 0, err
	}
	return scanPlacesPage(rows, true)
}

func (s *Store) CityDishesPage(ctx context.Context, cityID int64, byCount bool, prior domain.RankPrior, offset, limit int) ([]domain.Dish, int, error) {
	rows, err := s.pool.Query(ctx, `SELECT `+dishColumns+`,
			0, count(*) OVER()
		FROM dishes d
		JOIN places p ON p.id = d.place_id
		JOIN cities c ON c.id = p.city_id
		LEFT JOIN LATERAL (SELECT currency_minor FROM countries WHERE currency = d.currency LIMIT 1) co ON true
		LEFT JOIN dish_ratings r ON r.dish_id = d.id
		WHERE p.city_id = $1 AND d.hidden_at IS NULL AND p.hidden_at IS NULL
		GROUP BY d.id, p.name, p.osm_aliases, p.city_id, c.name, co.currency_minor
		ORDER BY CASE WHEN $2 THEN count(r.score) ELSE 0 END DESC,
			count(r.score) = 0, `+bayesianOrder(5, 6)+`, count(r.score) DESC, d.name, d.id
		LIMIT $3 OFFSET $4`, cityID, byCount, limit, offset, prior.Weight, int64(prior.Score))
	if err != nil {
		return nil, 0, err
	}
	return scanDishesPage(rows, true)
}

const cityNameMatch = `(c.name ILIKE $1 ESCAPE '\' OR EXISTS (
	SELECT FROM unnest(c.osm_aliases) AS alias WHERE alias ILIKE $1 ESCAPE '\'))`

func (s *Store) CitiesPage(ctx context.Context, query string, offset, limit int) ([]domain.CityStat, int, error) {
	rows, err := s.pool.Query(ctx, `SELECT c.id, c.name, c.country_code,
			count(p.id), count(*) OVER()
		FROM cities c
		LEFT JOIN places p ON p.city_id = c.id AND p.hidden_at IS NULL
		WHERE `+cityNameMatch+`
		GROUP BY c.id
		ORDER BY c.name, c.id
		LIMIT $2 OFFSET $3`, ilikePattern(query), limit, offset)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()
	var out []domain.CityStat
	total := 0
	for rows.Next() {
		var c domain.CityStat
		if err := rows.Scan(&c.ID, &c.Name, &c.CountryCode, &c.Places, &total); err != nil {
			return nil, 0, err
		}
		out = append(out, c)
	}
	return out, total, rows.Err()
}

func (s *Store) AddDish(ctx context.Context, d domain.Dish, userID int64, now time.Time) (int64, error) {
	var price *int64
	var currency *string
	var priceAt *time.Time
	var priceBy *int64
	if d.Price != nil {
		price, currency = &d.Price.Minor, &d.Price.Currency
		priceAt, priceBy = &now, &userID
	}
	var id int64
	err := s.pool.QueryRow(ctx, `INSERT INTO dishes (place_id, name, price_minor, currency, price_updated_at, price_updated_by, created_by, created_at)
		SELECT p.id, $2, $3, $4, $5, $6, $7, $8
		FROM places p WHERE `+visiblePlaceID+` FOR SHARE OF p
		RETURNING id`, d.PlaceID, d.Name, price, currency, priceAt, priceBy, userID, now).Scan(&id)
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == "23505" {
		return 0, domain.ValidationError(domain.ErrDuplicateDish)
	}
	if err != nil {
		return 0, fmt.Errorf("добавление блюда: %w", notFound(err))
	}
	return id, nil
}

func (s *Store) UpdateDishPrice(ctx context.Context, dishID int64, price domain.Money, userID int64, now time.Time) error {
	tag, err := s.pool.Exec(ctx, `WITH updated AS (
			UPDATE dishes d
			SET price_minor = $2, currency = $3, price_updated_at = $4, price_updated_by = $5
			FROM places p
			WHERE d.id = $1 AND d.place_id = p.id AND d.hidden_at IS NULL AND p.hidden_at IS NULL
			RETURNING d.price_updated_by, d.price_updated_at
		)
		INSERT INTO analytics_events (user_id, event, created_at)
		SELECT price_updated_by, $6, price_updated_at FROM updated`,
		dishID, price.Minor, price.Currency, now, userID, domain.EventDishPrice)
	if err := affected(tag, err); err != nil {
		return fmt.Errorf("обновление цены блюда: %w", err)
	}
	return nil
}

const dishSelect = `SELECT ` + dishColumns + `
	FROM dishes d
	JOIN places p ON p.id = d.place_id
	JOIN cities c ON c.id = p.city_id
	LEFT JOIN LATERAL (SELECT currency_minor FROM countries WHERE currency = d.currency LIMIT 1) co ON true
	LEFT JOIN dish_ratings r ON r.dish_id = d.id`

func (s *Store) Dishes(ctx context.Context, placeID int64, prior domain.RankPrior) ([]domain.Dish, error) {
	rows, err := s.pool.Query(ctx, dishSelect+`
		WHERE d.place_id = $1 AND d.hidden_at IS NULL AND p.hidden_at IS NULL
		GROUP BY d.id, p.name, p.osm_aliases, p.city_id, c.name, co.currency_minor
		ORDER BY count(r.score) = 0, `+bayesianOrder(2, 3)+`, count(r.score) DESC, d.name, d.id`,
		placeID, prior.Weight, int64(prior.Score))
	if err != nil {
		return nil, err
	}
	return scanDishes(rows)
}

func (s *Store) FindDishByName(ctx context.Context, placeID int64, name string) (*domain.Dish, error) {
	rows, err := s.pool.Query(ctx, dishSelect+`
		WHERE d.place_id = $1 AND lower(d.name) = lower($2) AND d.hidden_at IS NULL AND p.hidden_at IS NULL
		GROUP BY d.id, p.name, p.osm_aliases, p.city_id, c.name, co.currency_minor
		LIMIT 1`, placeID, name)
	if err != nil {
		return nil, err
	}
	dishes, err := scanDishes(rows)
	if err != nil {
		return nil, err
	}
	if len(dishes) == 0 {
		return nil, nil
	}
	return &dishes[0], nil
}

func (s *Store) Dish(ctx context.Context, id int64) (domain.Dish, error) {
	rows, err := s.pool.Query(ctx, dishSelect+`
		WHERE d.id = $1 AND d.hidden_at IS NULL AND p.hidden_at IS NULL
		GROUP BY d.id, p.name, p.osm_aliases, p.city_id, c.name, co.currency_minor`, id)
	if err != nil {
		return domain.Dish{}, err
	}
	dishes, err := scanDishes(rows)
	if err != nil {
		return domain.Dish{}, err
	}
	if len(dishes) == 0 {
		return domain.Dish{}, domain.ErrNotFound
	}
	return dishes[0], nil
}

func (s *Store) RatePlace(ctx context.Context, placeID, userID int64, score domain.Score, since time.Time, dailyLimit int, now time.Time) error {
	return s.rate(ctx, placeRatings, `SELECT id FROM places WHERE id = $1 AND hidden_at IS NULL FOR SHARE`,
		placeID, userID, score, now, since, dailyLimit)
}

func (s *Store) RateDish(ctx context.Context, dishID, userID int64, score domain.Score, since time.Time, dailyLimit int, now time.Time) error {
	return s.rate(ctx, dishRatings, `SELECT d.id FROM dishes d JOIN places p ON p.id = d.place_id
		WHERE d.id = $1 AND d.hidden_at IS NULL AND p.hidden_at IS NULL FOR SHARE OF p`,
		dishID, userID, score, now, since, dailyLimit)
}

func (s *Store) HidePlace(ctx context.Context, placeID int64, now time.Time) error {
	tag, err := s.pool.Exec(ctx, `UPDATE places SET hidden_at = $2 WHERE id = $1 AND hidden_at IS NULL`, placeID, now)
	return affected(tag, err)
}

func (s *Store) SetYandexReviewsURL(ctx context.Context, userID, placeID int64, link string) error {
	tag, err := s.pool.Exec(ctx, `UPDATE places SET yandex_reviews_url = $2, yandex_reviews_updated_by = $3
		WHERE id = $1 AND hidden_at IS NULL`, placeID, link, userID)
	return affected(tag, err)
}

func (s *Store) UnhidePlace(ctx context.Context, placeID int64) error {
	var count int
	err := s.pool.QueryRow(ctx, `WITH restored AS (
		UPDATE places
		SET hidden_at = NULL
		WHERE id = $1 AND merged_into IS NULL
		RETURNING id
	), cleared AS (
		DELETE FROM reports
		WHERE target_kind = 'place' AND target_id IN (SELECT id FROM restored) AND reason = 'closed'
	)
	SELECT count(*) FROM restored`, placeID).Scan(&count)
	if err != nil {
		return err
	}
	if count == 0 {
		return domain.ErrNotFound
	}
	return nil
}

func (s *Store) HideDish(ctx context.Context, dishID int64, now time.Time) error {
	tag, err := s.pool.Exec(ctx, `UPDATE dishes SET hidden_at = $2 WHERE id = $1 AND hidden_at IS NULL`, dishID, now)
	return affected(tag, err)
}

func (s *Store) MergePlace(ctx context.Context, targetID, duplicateID int64, now time.Time) error {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	rows, err := tx.Query(ctx, `SELECT id, city_id FROM places WHERE id IN ($1, $2) AND hidden_at IS NULL ORDER BY id FOR UPDATE`, targetID, duplicateID)
	if err != nil {
		return err
	}
	var cityIDs []int64
	for rows.Next() {
		var id, cityID int64
		if err := rows.Scan(&id, &cityID); err != nil {
			rows.Close()
			return err
		}
		cityIDs = append(cityIDs, cityID)
	}
	if err := rows.Err(); err != nil {
		rows.Close()
		return err
	}
	rows.Close()
	if len(cityIDs) != 2 || cityIDs[0] != cityIDs[1] {
		return domain.ErrNotFound
	}

	queries := []struct {
		sql  string
		args []any
	}{
		{
			`INSERT INTO place_ratings (place_id, user_id, score, review, photo_file_id, media_hidden_at, created_at, updated_at)
			SELECT $1, user_id, score, review, photo_file_id, media_hidden_at, created_at, updated_at
			FROM place_ratings WHERE place_id = $2
			ON CONFLICT (place_id, user_id) DO NOTHING`,
			[]any{targetID, duplicateID},
		},
		{
			`DELETE FROM place_ratings WHERE place_id = $1`,
			[]any{duplicateID},
		},
		{
			`INSERT INTO dish_ratings (dish_id, user_id, score, review, photo_file_id, media_hidden_at, created_at, updated_at)
			SELECT td.id, dr.user_id, dr.score, dr.review, dr.photo_file_id, dr.media_hidden_at, dr.created_at, dr.updated_at
			FROM dishes dd
			JOIN dishes td ON td.place_id = $1 AND td.hidden_at IS NULL AND lower(td.name) = lower(dd.name)
			JOIN dish_ratings dr ON dr.dish_id = dd.id
			WHERE dd.place_id = $2 AND dd.hidden_at IS NULL
			ON CONFLICT (dish_id, user_id) DO NOTHING`,
			[]any{targetID, duplicateID},
		},
		{
			`DELETE FROM dish_ratings WHERE dish_id IN (
				SELECT dd.id FROM dishes dd
				JOIN dishes td ON td.place_id = $1 AND td.hidden_at IS NULL AND lower(td.name) = lower(dd.name)
				WHERE dd.place_id = $2 AND dd.hidden_at IS NULL
			)`,
			[]any{targetID, duplicateID},
		},
		{
			`UPDATE dishes dd SET hidden_at = $3
			WHERE dd.place_id = $2 AND dd.hidden_at IS NULL
				AND EXISTS (
					SELECT 1 FROM dishes td
					WHERE td.place_id = $1 AND td.hidden_at IS NULL AND lower(td.name) = lower(dd.name)
				)`,
			[]any{targetID, duplicateID, now},
		},
		{
			`UPDATE dishes SET place_id = $1 WHERE place_id = $2 AND hidden_at IS NULL`,
			[]any{targetID, duplicateID},
		},
		{
			`INSERT INTO saved_places (user_id, place_id, created_at)
			SELECT user_id, $1, created_at FROM saved_places WHERE place_id = $2
			ON CONFLICT (user_id, place_id) DO NOTHING`,
			[]any{targetID, duplicateID},
		},
		{
			`DELETE FROM saved_places WHERE place_id = $1`,
			[]any{duplicateID},
		},
		{
			`INSERT INTO rating_reminders (user_id, place_id, due_at)
			SELECT rr.user_id, $1, rr.due_at FROM rating_reminders rr
			WHERE rr.place_id = $2
				AND NOT EXISTS (SELECT 1 FROM place_ratings r WHERE r.place_id = $1 AND r.user_id = rr.user_id)
			ON CONFLICT (user_id, place_id) DO UPDATE SET due_at = LEAST(rating_reminders.due_at, EXCLUDED.due_at)`,
			[]any{targetID, duplicateID},
		},
		{
			`DELETE FROM rating_reminders WHERE place_id = $1`,
			[]any{duplicateID},
		},
		{
			`UPDATE places SET merged_into = $1 WHERE merged_into = $2`,
			[]any{targetID, duplicateID},
		},
		{
			`UPDATE places SET hidden_at = $2, merged_into = $3 WHERE id = $1`,
			[]any{duplicateID, now, targetID},
		},
	}
	for _, q := range queries {
		if _, err := tx.Exec(ctx, q.sql, q.args...); err != nil {
			return err
		}
	}
	return tx.Commit(ctx)
}

func (s *Store) PreferredCityID(ctx context.Context, userID int64) (int64, error) {
	var id int64
	err := s.pool.QueryRow(ctx, `SELECT coalesce(u.preferred_city_id,
  (SELECT city_id FROM places WHERE created_by = $1 ORDER BY id DESC LIMIT 1), 0)
  FROM users u WHERE u.telegram_id = $1`, userID).Scan(&id)
	if errors.Is(err, pgx.ErrNoRows) {
		return 0, nil
	}
	return id, err
}

func (s *Store) SetPreferredCity(ctx context.Context, userID, cityID int64) error {
	tag, err := s.pool.Exec(ctx, `UPDATE users SET preferred_city_id = $2 WHERE telegram_id = $1
  AND EXISTS (SELECT 1 FROM cities WHERE id = $2)`, userID, cityID)
	if err != nil {
		return fmt.Errorf("сохранение выбранного города: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return domain.ErrNotFound
	}
	return nil
}

func (s *Store) SearchPlaces(ctx context.Context, query string, preferredCityID int64, prior domain.RankPrior, limit int) ([]domain.Place, error) {
	pattern := ilikePattern(query)
	const placeNameMatch = `(p.name ILIKE $1 ESCAPE '\' OR EXISTS (
		SELECT FROM unnest(p.osm_aliases) AS alias WHERE alias ILIKE $1 ESCAPE '\'))`
	rows, err := s.pool.Query(ctx, `SELECT `+placeColumns+`, 0 `+placeJoins+`
		WHERE p.hidden_at IS NULL
			AND (`+placeNameMatch+` OR `+cityNameMatch+` OR (char_length($2) >= 3 AND word_similarity($2, p.name) >= 0.35))
		GROUP BY p.id, c.name
		ORDER BY (p.city_id = $3) DESC,
			`+placeNameMatch+` DESC,
			word_similarity($2, p.name) DESC,
			count(r.score) = 0,
			`+bayesianOrder(5, 6)+`,
			count(r.score) DESC,
			p.name
		LIMIT $4`, pattern, query, preferredCityID, limit, prior.Weight, int64(prior.Score))
	if err != nil {
		return nil, err
	}
	return scanPlaces(rows)
}

func (s *Store) SearchDishes(ctx context.Context, query string, preferredCityID int64, prior domain.RankPrior, limit int) ([]domain.Dish, error) {
	pattern := ilikePattern(query)
	rows, err := s.pool.Query(ctx, dishSelect+`
		WHERE d.hidden_at IS NULL AND p.hidden_at IS NULL
			AND (d.name ILIKE $1 ESCAPE '\' OR (char_length($2) >= 3 AND word_similarity($2, d.name) >= 0.35))
		GROUP BY d.id, p.name, p.osm_aliases, p.city_id, c.name, co.currency_minor
		ORDER BY (p.city_id = $3) DESC,
			(d.name ILIKE $1 ESCAPE '\') DESC,
			word_similarity($2, d.name) DESC,
			count(r.score) = 0,
			`+bayesianOrder(5, 6)+`,
			count(r.score) DESC,
			d.name
		LIMIT $4`, pattern, query, preferredCityID, limit, prior.Weight, int64(prior.Score))
	if err != nil {
		return nil, err
	}
	return scanDishes(rows)
}

func ilikePattern(s string) string {
	return "%" + strings.NewReplacer(`\`, `\\`, `%`, `\%`, `_`, `\_`).Replace(s) + "%"
}

const ratingCreatedEvent = "'rating_created'"

func (s *Store) DailyRatings(ctx context.Context, userID int64, since time.Time) (int, error) {
	var count int
	err := s.pool.QueryRow(ctx, `SELECT count(*) FROM analytics_events
		WHERE event = `+ratingCreatedEvent+` AND user_id = $1 AND created_at >= $2`, userID, since).Scan(&count)
	return count, err
}

func (s *Store) DailyContributions(ctx context.Context, userID int64, since time.Time) (int, error) {
	var count int
	err := s.pool.QueryRow(ctx, `SELECT
		(SELECT count(*) FROM places WHERE created_by = $1 AND created_at >= $2) +
		(SELECT count(*) FROM dishes WHERE created_by = $1 AND created_at >= $2) +
		(SELECT count(*) FROM reports WHERE user_id = $1 AND created_at >= $2) +
		(SELECT count(*) FROM analytics_events WHERE user_id = $1 AND event IN ($3, $4) AND created_at >= $2)`,
		userID, since, domain.EventReviewPhoto, domain.EventDishPrice).Scan(&count)
	return count, err
}

func (s *Store) ReportPlace(ctx context.Context, userID, placeID int64, reason domain.ReportReason, since, now time.Time) (bool, error) {
	var fresh bool
	err := s.pool.QueryRow(ctx, `WITH prev AS (
			SELECT created_at FROM reports WHERE user_id = $1 AND target_kind = 'place' AND target_id = $2
		)
		INSERT INTO reports (user_id, target_kind, target_id, reason, created_at)
		SELECT $1, 'place', id, $3, $5 FROM places WHERE id = $2 AND hidden_at IS NULL
		ON CONFLICT (user_id, target_kind, target_id) DO UPDATE SET reason = EXCLUDED.reason, created_at = EXCLUDED.created_at
		RETURNING NOT EXISTS (SELECT 1 FROM prev WHERE created_at >= $4)`, userID, placeID, string(reason), since, now).Scan(&fresh)
	if errors.Is(err, pgx.ErrNoRows) {
		return false, domain.ErrNotFound
	}
	if err != nil {
		return false, fmt.Errorf("сохранение жалобы на заведение: %w", err)
	}
	return fresh, nil
}

func (s *Store) ReportDish(ctx context.Context, userID, dishID int64, reason domain.ReportReason, since, now time.Time) (bool, error) {
	var fresh bool
	err := s.pool.QueryRow(ctx, `WITH prev AS (
			SELECT created_at FROM reports WHERE user_id = $1 AND target_kind = 'dish' AND target_id = $2
		)
		INSERT INTO reports (user_id, target_kind, target_id, reason, created_at)
		VALUES ($1, 'dish', $2, $3, $5)
		ON CONFLICT (user_id, target_kind, target_id) DO UPDATE SET reason = EXCLUDED.reason, created_at = EXCLUDED.created_at
		RETURNING NOT EXISTS (SELECT 1 FROM prev WHERE created_at >= $4)`, userID, dishID, string(reason), since, now).Scan(&fresh)
	return fresh, err
}

type ratingTable struct {
	name     string
	idColumn string
}

var (
	placeRatings = ratingTable{name: "place_ratings", idColumn: "place_id"}
	dishRatings  = ratingTable{name: "dish_ratings", idColumn: "dish_id"}
)

func (t ratingTable) sql(query string) string {
	return fmt.Sprintf(query, t.name, t.idColumn)
}

func (s *Store) SavePlaceReview(ctx context.Context, placeID, userID int64, review, photoFileID string, clearPhoto bool, now time.Time) (bool, error) {
	return s.saveReview(ctx, placeRatings, placeID, userID, review, photoFileID, clearPhoto, now)
}

func (s *Store) SaveDishReview(ctx context.Context, dishID, userID int64, review, photoFileID string, clearPhoto bool, now time.Time) (bool, error) {
	return s.saveReview(ctx, dishRatings, dishID, userID, review, photoFileID, clearPhoto, now)
}

func (s *Store) saveReview(ctx context.Context, t ratingTable, id, userID int64, review, photoFileID string, clearPhoto bool, now time.Time) (bool, error) {
	var newPhoto bool
	err := s.pool.QueryRow(ctx, t.sql(`WITH prev AS (
			SELECT photo_file_id FROM %[1]s WHERE %[2]s = $1 AND user_id = $2
		), saved AS (
			UPDATE %[1]s
			SET review = CASE WHEN $3 <> '' THEN $3 ELSE review END,
				photo_file_id = CASE WHEN $4 <> '' THEN $4 WHEN $5 = TRUE THEN '' ELSE photo_file_id END,
				media_hidden_at = NULL,
				updated_at = $6
			WHERE %[2]s = $1 AND user_id = $2
			RETURNING $4 <> '' AND (SELECT photo_file_id FROM prev) IS DISTINCT FROM $4 AS new_photo
		), logged AS (
			INSERT INTO analytics_events (user_id, event, created_at)
			SELECT $2, $7, $6 FROM saved WHERE new_photo
		)
		SELECT new_photo FROM saved`),
		id, userID, review, photoFileID, clearPhoto, now, domain.EventReviewPhoto).Scan(&newPhoto)
	return newPhoto, notFound(err)
}

func (s *Store) PlaceReviews(ctx context.Context, placeID int64, limit int) ([]domain.Review, error) {
	return s.reviews(ctx, placeRatings, placeID, limit)
}

func (s *Store) DishReviews(ctx context.Context, dishID int64, limit int) ([]domain.Review, error) {
	return s.reviews(ctx, dishRatings, dishID, limit)
}

func (s *Store) reviews(ctx context.Context, t ratingTable, id int64, limit int) ([]domain.Review, error) {
	query := t.sql(`WITH base AS (
			SELECT r.user_id,
				CASE WHEN u.public_name THEN coalesce(nullif(u.first_name, ''), nullif(u.username, ''), '') ELSE '' END AS author,
				r.score, r.review, r.photo_file_id, r.updated_at
			FROM %[1]s r
			JOIN users u ON u.telegram_id = r.user_id
			WHERE r.%[2]s = $1 AND r.media_hidden_at IS NULL AND (r.review <> '' OR r.photo_file_id <> '')
			ORDER BY r.updated_at DESC
			LIMIT $2
		)`) + `
		SELECT base.user_id, base.author, base.score, base.review, base.photo_file_id,
			coalesce(bp.places_added, 0), coalesce(bp.pioneered_count, 0), coalesce(bp.photo_reviews_count, 0),
			coalesce(bp.text_reviews_count, 0), coalesce(bp.dish_ratings_count, 0), coalesce(bp.cities_rated_count, 0)
		FROM base
		LEFT JOIN LATERAL (SELECT * FROM (` + authorBadgeSubquery("base.user_id") + `) q WHERE base.author <> '') bp ON true
		ORDER BY base.updated_at DESC, base.user_id`
	rows, err := s.pool.Query(ctx, query, id, limit)
	if err != nil {
		return nil, err
	}
	return scanReviews(rows)
}

func (s *Store) HidePlaceReview(ctx context.Context, placeID, userID int64, now time.Time) error {
	return s.hideReview(ctx, placeRatings, placeID, userID, now)
}

func (s *Store) HideDishReview(ctx context.Context, dishID, userID int64, now time.Time) error {
	return s.hideReview(ctx, dishRatings, dishID, userID, now)
}

func (s *Store) hideReview(ctx context.Context, t ratingTable, id, userID int64, now time.Time) error {
	tag, err := s.pool.Exec(ctx, t.sql(`UPDATE %[1]s SET review = '', photo_file_id = '', media_hidden_at = $3
		WHERE %[2]s = $1 AND user_id = $2 AND media_hidden_at IS NULL`), id, userID, now)
	return affected(tag, err)
}

func (s *Store) DeletePlaceRating(ctx context.Context, placeID, userID int64) error {
	return s.deleteRating(ctx, placeRatings, placeID, userID)
}

func (s *Store) DeleteDishRating(ctx context.Context, dishID, userID int64) error {
	return s.deleteRating(ctx, dishRatings, dishID, userID)
}

func (s *Store) DeleteDish(ctx context.Context, dishID, userID int64) error {
	tag, err := s.pool.Exec(ctx, `UPDATE dishes SET hidden_at = $2 WHERE id = $1 AND created_by = $3 AND hidden_at IS NULL`, dishID, time.Now(), userID)
	return affected(tag, err)
}

func (s *Store) deleteRating(ctx context.Context, t ratingTable, id, userID int64) error {
	tag, err := s.pool.Exec(ctx, t.sql(`DELETE FROM %[1]s WHERE %[2]s = $1 AND user_id = $2`), id, userID)
	return affected(tag, err)
}

func affected(tag pgconn.CommandTag, err error) error {
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return domain.ErrNotFound
	}
	return nil
}

func (s *Store) ToggleSavedPlace(ctx context.Context, userID, placeID int64, now time.Time) (bool, error) {
	tag, err := s.pool.Exec(ctx, `DELETE FROM saved_places WHERE user_id = $1 AND place_id = $2`, userID, placeID)
	if err != nil {
		return false, err
	}
	if tag.RowsAffected() > 0 {
		return false, nil
	}
	tag, err = s.pool.Exec(ctx, `INSERT INTO saved_places (user_id, place_id, created_at)
		SELECT $1, id, $3 FROM places WHERE id = $2 AND hidden_at IS NULL
		ON CONFLICT (user_id, place_id) DO NOTHING`, userID, placeID, now)
	if err != nil {
		return false, err
	}
	if tag.RowsAffected() == 0 {
		return false, domain.ErrNotFound
	}
	return true, nil
}

func (s *Store) SetPlaceLike(ctx context.Context, userID, placeID int64, value int8, now time.Time) error {
	tag, err := s.pool.Exec(ctx, `INSERT INTO place_likes (user_id, place_id, value, created_at)
		SELECT $1, id, $3, $4 FROM places WHERE id = $2 AND hidden_at IS NULL
		ON CONFLICT (user_id, place_id) DO UPDATE SET value = EXCLUDED.value, created_at = EXCLUDED.created_at`, userID, placeID, value, now)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return domain.ErrNotFound
	}
	return nil
}

func (s *Store) RemovePlaceLike(ctx context.Context, userID, placeID int64) error {
	_, err := s.pool.Exec(ctx, `DELETE FROM place_likes WHERE user_id = $1 AND place_id = $2`, userID, placeID)
	return err
}

func (s *Store) PlaceLikeValue(ctx context.Context, userID, placeID int64) (int8, bool, error) {
	var v int8
	err := s.pool.QueryRow(ctx, `SELECT value FROM place_likes WHERE user_id = $1 AND place_id = $2`, userID, placeID).Scan(&v)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return 0, false, nil
		}
		return 0, false, err
	}
	return v, true, nil
}

func (s *Store) PlaceLikeCounts(ctx context.Context, placeID int64) (int, int, error) {
	var likes, dislikes int
	err := s.pool.QueryRow(ctx, `SELECT
		COUNT(*) FILTER (WHERE value = 1),
		COUNT(*) FILTER (WHERE value = -1)
		FROM place_likes WHERE place_id = $1`, placeID).Scan(&likes, &dislikes)
	return likes, dislikes, err
}

func (s *Store) PlaceLikeCountsBulk(ctx context.Context, placeIDs []int64) (map[int64]domain.PlaceLikeCounts, error) {
	rows, err := s.pool.Query(ctx, `SELECT place_id,
		COUNT(*) FILTER (WHERE value = 1),
		COUNT(*) FILTER (WHERE value = -1)
		FROM place_likes WHERE place_id = ANY($1) GROUP BY place_id`, placeIDs)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make(map[int64]domain.PlaceLikeCounts, len(placeIDs))
	for rows.Next() {
		var id int64
		var counts domain.PlaceLikeCounts
		if err := rows.Scan(&id, &counts.Likes, &counts.Dislikes); err != nil {
			return nil, err
		}
		out[id] = counts
	}
	return out, rows.Err()
}

func (s *Store) PlaceLikeRanking(ctx context.Context, userID int64, global bool, cityID int64) ([]domain.PlaceLikeRank, error) {
	if global {
		rows, err := s.pool.Query(ctx, `SELECT p.id, p.name, COALESCE(c.name, ''), lc.likes, lc.dislikes
			FROM places p
			JOIN (
				SELECT place_id,
					COUNT(*) FILTER (WHERE value = 1) AS likes,
					COUNT(*) FILTER (WHERE value = -1) AS dislikes
				FROM place_likes GROUP BY place_id
			) lc ON lc.place_id = p.id
			LEFT JOIN cities c ON c.id = p.city_id
			WHERE p.hidden_at IS NULL
			  AND ($1::bigint = 0 OR p.city_id = $1)
			ORDER BY (lc.likes - lc.dislikes) DESC, (lc.likes + lc.dislikes) DESC, lc.likes DESC`, cityID)
		if err != nil {
			return nil, err
		}
		defer rows.Close()
		var out []domain.PlaceLikeRank
		for rows.Next() {
			var r domain.PlaceLikeRank
			if err := rows.Scan(&r.PlaceID, &r.Name, &r.CityName, &r.Likes, &r.Dislikes); err != nil {
				return nil, err
			}
			out = append(out, r)
		}
		if err := rows.Err(); err != nil {
			return nil, err
		}
		return out, nil
	}
	rows, err := s.pool.Query(ctx, `SELECT p.id, p.name, COALESCE(c.name, ''), COALESCE(lc.likes, 0), COALESCE(lc.dislikes, 0)
		FROM places p
		JOIN (
			SELECT place_id FROM place_likes WHERE user_id = $1
			UNION
			SELECT place_id FROM place_ratings WHERE user_id = $1
		) mine ON mine.place_id = p.id
		LEFT JOIN cities c ON c.id = p.city_id
		LEFT JOIN (
			SELECT place_id,
				COUNT(*) FILTER (WHERE value = 1) AS likes,
				COUNT(*) FILTER (WHERE value = -1) AS dislikes
			FROM place_likes GROUP BY place_id
		) lc ON lc.place_id = p.id
		WHERE p.hidden_at IS NULL
		  AND ($2::bigint = 0 OR p.city_id = $2)
		ORDER BY (COALESCE(lc.likes, 0) - COALESCE(lc.dislikes, 0)) DESC,
		         (COALESCE(lc.likes, 0) + COALESCE(lc.dislikes, 0)) DESC,
		         COALESCE(lc.likes, 0) DESC`, userID, cityID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []domain.PlaceLikeRank
	for rows.Next() {
		var r domain.PlaceLikeRank
		if err := rows.Scan(&r.PlaceID, &r.Name, &r.CityName, &r.Likes, &r.Dislikes); err != nil {
			return nil, err
		}
		out = append(out, r)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return out, nil
}

func (s *Store) UserMatchStats(ctx context.Context, userID int64) (domain.MatchStats, error) {
	var stats domain.MatchStats
	err := s.pool.QueryRow(ctx, `SELECT
		COUNT(*) FILTER (WHERE value = 1),
		COUNT(*) FILTER (WHERE value = -1)
		FROM place_likes WHERE user_id = $1`, userID).Scan(&stats.Likes, &stats.Dislikes)
	if err != nil {
		return stats, err
	}
	err = s.pool.QueryRow(ctx, `SELECT
		(SELECT COUNT(*) FROM place_ratings WHERE user_id = $1) +
		(SELECT COUNT(*) FROM dish_ratings WHERE user_id = $1)`, userID).Scan(&stats.Ratings)
	if err != nil {
		return stats, err
	}
	rows, err := s.pool.Query(ctx, `SELECT day::text, likes, dislikes, ratings FROM (
		SELECT d.day,
			COALESCE(l.likes, 0) AS likes,
			COALESCE(l.dislikes, 0) AS dislikes,
			COALESCE(r.ratings, 0) AS ratings
		FROM generate_series(
			COALESCE((SELECT MIN(created_at)::date FROM place_likes WHERE user_id = $1), CURRENT_DATE),
			CURRENT_DATE, INTERVAL '1 day') AS d(day)
		LEFT JOIN (
			SELECT created_at::date AS day,
				COUNT(*) FILTER (WHERE value = 1) AS likes,
				COUNT(*) FILTER (WHERE value = -1) AS dislikes
			FROM place_likes WHERE user_id = $1 GROUP BY created_at::date
		) l ON l.day = d.day
		LEFT JOIN (
			SELECT updated_at::date AS day, COUNT(*) AS ratings
			FROM place_ratings WHERE user_id = $1 GROUP BY updated_at::date
		) r ON r.day = d.day
	) x ORDER BY day`, userID)
	if err != nil {
		return stats, err
	}
	defer rows.Close()
	for rows.Next() {
		var d domain.MatchDayStats
		if err := rows.Scan(&d.Day, &d.Likes, &d.Dislikes, &d.Ratings); err != nil {
			return stats, err
		}
		stats.ByDay = append(stats.ByDay, d)
	}
	return stats, rows.Err()
}

func (s *Store) GlobalMatchStats(ctx context.Context) (domain.MatchStats, error) {
	var stats domain.MatchStats
	err := s.pool.QueryRow(ctx, `SELECT
		COUNT(*) FILTER (WHERE value = 1),
		COUNT(*) FILTER (WHERE value = -1)
		FROM place_likes`).Scan(&stats.Likes, &stats.Dislikes)
	if err != nil {
		return stats, err
	}
	err = s.pool.QueryRow(ctx, `SELECT
		(SELECT COUNT(*) FROM place_ratings) +
		(SELECT COUNT(*) FROM dish_ratings)`).Scan(&stats.Ratings)
	if err != nil {
		return stats, err
	}
	rows, err := s.pool.Query(ctx, `SELECT day::text, likes, dislikes, ratings FROM (
		SELECT d.day,
			COALESCE(l.likes, 0) AS likes,
			COALESCE(l.dislikes, 0) AS dislikes,
			COALESCE(r.ratings, 0) AS ratings
		FROM generate_series(
			COALESCE((SELECT MIN(created_at)::date FROM place_likes), CURRENT_DATE),
			CURRENT_DATE, INTERVAL '1 day') AS d(day)
		LEFT JOIN (
			SELECT created_at::date AS day,
				COUNT(*) FILTER (WHERE value = 1) AS likes,
				COUNT(*) FILTER (WHERE value = -1) AS dislikes
			FROM place_likes GROUP BY created_at::date
		) l ON l.day = d.day
		LEFT JOIN (
			SELECT updated_at::date AS day, COUNT(*) AS ratings
			FROM place_ratings GROUP BY updated_at::date
		) r ON r.day = d.day
	) x ORDER BY day`)
	if err != nil {
		return stats, err
	}
	defer rows.Close()
	for rows.Next() {
		var d domain.MatchDayStats
		if err := rows.Scan(&d.Day, &d.Likes, &d.Dislikes, &d.Ratings); err != nil {
			return stats, err
		}
		stats.ByDay = append(stats.ByDay, d)
	}
	return stats, rows.Err()
}

func (s *Store) SetRatingReminder(ctx context.Context, userID, placeID int64, dueAt time.Time) error {
	tag, err := s.pool.Exec(ctx, `INSERT INTO rating_reminders (user_id, place_id, due_at)
		SELECT $1, id, $3 FROM places WHERE id = $2 AND hidden_at IS NULL
		ON CONFLICT (user_id, place_id) DO UPDATE SET due_at = EXCLUDED.due_at`, userID, placeID, dueAt)
	return affected(tag, err)
}

func (s *Store) CancelRatingReminder(ctx context.Context, userID, placeID int64) error {
	_, err := s.pool.Exec(ctx, `DELETE FROM rating_reminders WHERE user_id = $1 AND place_id = $2`, userID, placeID)
	return err
}

func (s *Store) TakeDueRatingReminders(ctx context.Context, now time.Time, limit int) ([]domain.RatingReminder, error) {
	rows, err := s.pool.Query(ctx, `WITH due AS (
			DELETE FROM rating_reminders
			WHERE (user_id, place_id) IN (
				SELECT user_id, place_id FROM rating_reminders
				WHERE due_at <= $1
				ORDER BY due_at
				LIMIT $2
				FOR UPDATE SKIP LOCKED
			)
			RETURNING user_id, place_id
		)
		SELECT d.user_id, u.lang, p.id, p.name, coalesce(p.osm_aliases, '{}')
		FROM due d
		JOIN users u ON u.telegram_id = d.user_id
		JOIN places p ON p.id = d.place_id AND p.hidden_at IS NULL
		WHERE NOT EXISTS (SELECT 1 FROM place_ratings r WHERE r.place_id = d.place_id AND r.user_id = d.user_id)
		ORDER BY d.user_id, p.id`, now, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []domain.RatingReminder
	for rows.Next() {
		var r domain.RatingReminder
		var lang string
		var placeName string
		var aliases []string
		if err := rows.Scan(&r.UserID, &lang, &r.PlaceID, &placeName, &aliases); err != nil {
			return nil, err
		}
		r.Lang = domain.Lang(lang)
		r.PlaceName = domain.Place{Name: placeName, Aliases: aliases}.DisplayName(r.Lang)
		out = append(out, r)
	}
	return out, rows.Err()
}

func (s *Store) IsPlaceSaved(ctx context.Context, userID, placeID int64) (bool, error) {
	var saved bool
	err := s.pool.QueryRow(ctx, `SELECT EXISTS (
		SELECT 1 FROM saved_places sp
		JOIN places p ON p.id = sp.place_id
		WHERE sp.user_id = $1 AND sp.place_id = $2 AND p.hidden_at IS NULL
	)`, userID, placeID).Scan(&saved)
	return saved, err
}

func (s *Store) SavedPlaces(ctx context.Context, userID int64, limit int) ([]domain.Place, error) {
	rows, err := s.pool.Query(ctx, `SELECT `+placeColumns+`, 0 `+placeJoins+`
		JOIN saved_places sp ON sp.place_id = p.id AND sp.user_id = $1
		WHERE p.hidden_at IS NULL
		GROUP BY p.id, c.name, sp.created_at
		ORDER BY sp.created_at DESC, p.id DESC
		LIMIT $2`, userID, limit)
	if err != nil {
		return nil, err
	}
	return scanPlaces(rows)
}

func (s *Store) PlacePioneer(ctx context.Context, placeID int64) (string, []domain.Badge, error) {
	var name string
	var prof domain.AuthorProfile
	err := s.pool.QueryRow(ctx, `WITH first_r AS (
			SELECT u.telegram_id AS user_id,
				CASE WHEN u.public_name THEN coalesce(nullif(u.first_name, ''), nullif(u.username, ''), '') ELSE '' END AS name
			FROM place_ratings r
			JOIN users u ON u.telegram_id = r.user_id
			WHERE r.place_id = $1
			ORDER BY r.created_at ASC, r.user_id ASC
			LIMIT 1
		)
		SELECT first_r.name,
			coalesce(bp.places_added, 0), coalesce(bp.pioneered_count, 0), coalesce(bp.photo_reviews_count, 0),
			coalesce(bp.text_reviews_count, 0), coalesce(bp.dish_ratings_count, 0), coalesce(bp.cities_rated_count, 0)
		FROM first_r
		LEFT JOIN LATERAL (SELECT * FROM (`+authorBadgeSubquery("first_r.user_id")+`) q WHERE first_r.name <> '') bp ON true`, placeID).Scan(
		&name, &prof.PlacesAdded, &prof.PioneeredCount, &prof.PhotoReviewsCount,
		&prof.TextReviewsCount, &prof.DishRatingsCount, &prof.CitiesRatedCount,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return "", nil, nil
	}
	if err != nil {
		return "", nil, err
	}
	if name == "" {
		return "", nil, nil
	}
	return name, prof.Badges(), nil
}

func (s *Store) UserRatings(ctx context.Context, userID int64, limit int) ([]domain.UserRating, error) {
	rows, err := s.pool.Query(ctx, `SELECT is_place, id, place_id, name, aliases, ctx_name, city_name, score
		FROM (
			SELECT TRUE AS is_place, p.id AS id, p.id AS place_id, p.name AS name, coalesce(p.osm_aliases, '{}') AS aliases, c.name AS ctx_name, c.name AS city_name, pr.score AS score, pr.updated_at AS updated_at
			FROM place_ratings pr
			JOIN places p ON p.id = pr.place_id
			JOIN cities c ON c.id = p.city_id
			WHERE pr.user_id = $1 AND p.hidden_at IS NULL
			UNION ALL
			SELECT FALSE AS is_place, d.id AS id, p.id AS place_id, d.name AS name, coalesce(p.osm_aliases, '{}') AS aliases, p.name AS ctx_name, c.name AS city_name, dr.score AS score, dr.updated_at AS updated_at
			FROM dish_ratings dr
			JOIN dishes d ON d.id = dr.dish_id
			JOIN places p ON p.id = d.place_id
			JOIN cities c ON c.id = p.city_id
			WHERE dr.user_id = $1 AND d.hidden_at IS NULL AND p.hidden_at IS NULL
		) items
		ORDER BY updated_at DESC, is_place DESC, id DESC
		LIMIT $2`, userID, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []domain.UserRating
	for rows.Next() {
		var r domain.UserRating
		if err := rows.Scan(&r.Place, &r.ID, &r.PlaceID, &r.Name, &r.Aliases, &r.Context, &r.City, &r.Score); err != nil {
			return nil, err
		}
		out = append(out, r)
	}
	return out, rows.Err()
}

func (s *Store) UserPlaceScore(ctx context.Context, placeID, userID int64) (domain.Score, error) {
	return s.userScore(ctx, placeRatings, placeID, userID)
}

func (s *Store) UserPlaceScores(ctx context.Context, userID int64) (map[int64]domain.Score, error) {
	rows, err := s.pool.Query(ctx, `SELECT place_id, score FROM place_ratings WHERE user_id = $1`, userID)
	return scanScoreMap(rows, err, "оценки заведений пользователя")
}

func (s *Store) UserPlaceDishScores(ctx context.Context, userID, placeID int64) (map[int64]domain.Score, error) {
	rows, err := s.pool.Query(ctx, `SELECT dr.dish_id, dr.score
		FROM dish_ratings dr
		JOIN dishes d ON d.id = dr.dish_id
		WHERE dr.user_id = $1 AND d.place_id = $2 AND d.hidden_at IS NULL`, userID, placeID)
	return scanScoreMap(rows, err, "оценки блюд пользователя в заведении")
}

func scanScoreMap(rows pgx.Rows, queryErr error, label string) (map[int64]domain.Score, error) {
	if queryErr != nil {
		return nil, fmt.Errorf("%s: %w", label, queryErr)
	}
	defer rows.Close()
	scores := make(map[int64]domain.Score)
	for rows.Next() {
		var targetID int64
		var score domain.Score
		if err := rows.Scan(&targetID, &score); err != nil {
			return nil, fmt.Errorf("%s: %w", label, err)
		}
		scores[targetID] = score
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("%s: %w", label, err)
	}
	return scores, nil
}

func (s *Store) UserDishScore(ctx context.Context, dishID, userID int64) (domain.Score, error) {
	return s.userScore(ctx, dishRatings, dishID, userID)
}

func (s *Store) userScore(ctx context.Context, t ratingTable, id, userID int64) (domain.Score, error) {
	var score domain.Score
	err := s.pool.QueryRow(ctx, t.sql(`SELECT score FROM %[1]s WHERE %[2]s = $1 AND user_id = $2`), id, userID).Scan(&score)
	if errors.Is(err, pgx.ErrNoRows) {
		return 0, nil
	}
	return score, err
}

func scanReviews(rows pgx.Rows) ([]domain.Review, error) {
	defer rows.Close()
	var out []domain.Review
	for rows.Next() {
		var r domain.Review
		var prof domain.AuthorProfile
		if err := rows.Scan(&r.UserID, &r.Author, &r.Score, &r.Text, &r.PhotoFileID,
			&prof.PlacesAdded, &prof.PioneeredCount, &prof.PhotoReviewsCount,
			&prof.TextReviewsCount, &prof.DishRatingsCount, &prof.CitiesRatedCount); err != nil {
			return nil, err
		}
		if r.Author != "" {
			r.Badges = prof.Badges()
		}
		out = append(out, r)
	}
	return out, rows.Err()
}

func (s *Store) rate(ctx context.Context, t ratingTable, target string, id, userID int64, score domain.Score, now, since time.Time, dailyLimit int) error {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	if _, err := tx.Exec(ctx, `SELECT pg_advisory_xact_lock($1)`, userID); err != nil {
		return err
	}
	var targetExists, saved bool
	err = tx.QueryRow(ctx, t.sql(`WITH target AS (`+target+`), saved AS (
		INSERT INTO %[1]s (%[2]s, user_id, score, created_at, updated_at)
		SELECT id, $2, $3, $4, $4 FROM target
		WHERE $6::int <= 0
			OR EXISTS (SELECT 1 FROM %[1]s WHERE %[2]s = target.id AND user_id = $2 FOR UPDATE)
			OR (SELECT count(*) FROM analytics_events
				WHERE event = `+ratingCreatedEvent+` AND user_id = $2 AND created_at >= $5) < $6::int
		ON CONFLICT (%[2]s, user_id) DO UPDATE SET score = EXCLUDED.score, updated_at = EXCLUDED.updated_at
		RETURNING xmax = 0 AS created
	), logged AS (
		INSERT INTO analytics_events (user_id, event, created_at)
		SELECT $2, `+ratingCreatedEvent+`, $4 FROM saved WHERE created
	)
	SELECT EXISTS (SELECT 1 FROM target), EXISTS (SELECT 1 FROM saved)`),
		id, userID, score, now, since, dailyLimit).Scan(&targetExists, &saved)
	if err != nil {
		return fmt.Errorf("сохранение оценки и учёт лимита: %w", err)
	}
	if !targetExists {
		return domain.ErrNotFound
	}
	if !saved {
		return domain.ErrRateLimit
	}
	if t == placeRatings {
		if _, err := tx.Exec(ctx, `DELETE FROM rating_reminders WHERE user_id = $1 AND place_id = $2`, userID, id); err != nil {
			return fmt.Errorf("отмена напоминания после оценки: %w", err)
		}
	}
	return tx.Commit(ctx)
}

func scanPlaces(rows pgx.Rows) ([]domain.Place, error) {
	places, _, err := scanPlacesPage(rows, false)
	return places, err
}

func scanPlacesPage(rows pgx.Rows, withTotal bool) ([]domain.Place, int, error) {
	defer rows.Close()
	var out []domain.Place
	total := 0
	for rows.Next() {
		var p domain.Place
		var lat, lon *float64
		var err error
		if withTotal {
			err = rows.Scan(&p.ID, &p.CityID, &p.CityName, &p.Name, &p.Aliases, &p.Address, &lat, &lon, &p.OSMID,
				&p.OSMShawarmaTagged, &p.Rating.Score, &p.Rating.Count, &p.FirstRatedAt, &p.LastRatedAt, &p.YandexReviewsURL, &p.CreatedBy, &p.Distance, &total)
		} else {
			err = rows.Scan(&p.ID, &p.CityID, &p.CityName, &p.Name, &p.Aliases, &p.Address, &lat, &lon, &p.OSMID,
				&p.OSMShawarmaTagged, &p.Rating.Score, &p.Rating.Count, &p.FirstRatedAt, &p.LastRatedAt, &p.YandexReviewsURL, &p.CreatedBy, &p.Distance)
		}
		if err != nil {
			return nil, 0, err
		}
		if lat != nil && lon != nil {
			p.Point = &domain.Point{Lat: *lat, Lon: *lon}
		}
		out = append(out, p)
	}
	return out, total, rows.Err()
}

func scanDishes(rows pgx.Rows) ([]domain.Dish, error) {
	dishes, _, err := scanDishesPage(rows, false)
	return dishes, err
}

func scanDishesPage(rows pgx.Rows, withExtra bool) ([]domain.Dish, int, error) {
	defer rows.Close()
	var out []domain.Dish
	total := 0
	for rows.Next() {
		var d domain.Dish
		var price *int64
		var currency *string
		var digits int
		var err error
		if withExtra {
			err = rows.Scan(&d.ID, &d.PlaceID, &d.CreatedBy, &d.PlaceName, &d.PlaceAliases, &d.CityID, &d.CityName, &d.Name, &price, &currency, &digits, &d.PriceUpdatedAt,
				&d.Rating.Score, &d.Rating.Count, &d.LastRatedAt, &d.Distance, &total)
		} else {
			err = rows.Scan(&d.ID, &d.PlaceID, &d.CreatedBy, &d.PlaceName, &d.PlaceAliases, &d.CityID, &d.CityName, &d.Name, &price, &currency, &digits, &d.PriceUpdatedAt,
				&d.Rating.Score, &d.Rating.Count, &d.LastRatedAt)
		}
		if err != nil {
			return nil, 0, err
		}
		if price != nil && currency != nil {
			d.Price = &domain.Money{Minor: *price, Currency: *currency, Digits: digits}
		}
		out = append(out, d)
	}
	return out, total, rows.Err()
}

func (s *Store) SavedPlaceIDs(ctx context.Context, userID int64, ids []int64) (map[int64]bool, error) {
	saved := make(map[int64]bool, len(ids))
	if len(ids) == 0 {
		return saved, nil
	}
	rows, err := s.pool.Query(ctx, `SELECT place_id FROM saved_places WHERE user_id = $1 AND place_id = ANY($2::bigint[])`, userID, ids)
	if err != nil {
		return nil, fmt.Errorf("проверка сохранённых заведений: %w", err)
	}
	defer rows.Close()
	for rows.Next() {
		var placeID int64
		if err := rows.Scan(&placeID); err != nil {
			return nil, fmt.Errorf("чтение сохранённого заведения: %w", err)
		}
		saved[placeID] = true
	}
	return saved, rows.Err()
}

func (s *Store) RandomRatedPlaces(ctx context.Context, userID int64, exclude []int64, limit int) ([]domain.Place, error) {
	rows, err := s.pool.Query(ctx, `SELECT `+placeColumns+`, 0 `+placeJoins+`
		WHERE p.hidden_at IS NULL AND p.merged_into IS NULL
			AND NOT p.id = ANY(coalesce($1::bigint[], '{}'::bigint[]))
			AND EXISTS (SELECT 1 FROM place_ratings pr WHERE pr.place_id = p.id AND pr.user_id = $2)
		GROUP BY p.id, c.name
		ORDER BY random()
		LIMIT $3`, exclude, userID, limit)
	if err != nil {
		return nil, fmt.Errorf("выборка случайных оценённых заведений: %w", err)
	}
	return scanPlaces(rows)
}

const placeForeignContentSQL = `SELECT
	(SELECT count(*) FROM place_ratings WHERE place_id = $1 AND user_id <> $2) +
	(SELECT count(*) FROM dishes d WHERE d.place_id = $1 AND d.created_by <> $2) +
	(SELECT count(*) FROM dish_ratings r JOIN dishes d ON d.id = r.dish_id WHERE d.place_id = $1 AND r.user_id <> $2)`

type rowQuerier interface {
	QueryRow(ctx context.Context, sql string, args ...any) pgx.Row
}

func placeForeignContent(ctx context.Context, q rowQuerier, placeID, authorID int64) (int, error) {
	var count int
	if err := q.QueryRow(ctx, placeForeignContentSQL, placeID, authorID).Scan(&count); err != nil {
		return 0, fmt.Errorf("подсчёт чужих строк заведения: %w", err)
	}
	return count, nil
}

func (s *Store) HasForeignPlaceContent(ctx context.Context, placeID, authorID int64) (bool, error) {
	count, err := placeForeignContent(ctx, s.pool, placeID, authorID)
	if err != nil {
		return false, err
	}
	return count > 0, nil
}

func (s *Store) PhotoExists(ctx context.Context, fileID string) (bool, error) {
	var exists bool
	err := s.pool.QueryRow(ctx, `SELECT EXISTS (
		SELECT 1 FROM place_ratings WHERE photo_file_id = $1
		UNION ALL SELECT 1 FROM dish_ratings WHERE photo_file_id = $1
	)`, fileID).Scan(&exists)
	if err != nil {
		return false, fmt.Errorf("проверка фото отзыва: %w", err)
	}
	return exists, nil
}

func (s *Store) UpdatePlace(ctx context.Context, placeID, userID int64, name, address *string, cityID *int64, point *domain.Point) error {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return fmt.Errorf("начало транзакции правки заведения: %w", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()
	var createdBy int64
	err = tx.QueryRow(ctx, `SELECT created_by FROM places WHERE id = $1 AND hidden_at IS NULL FOR UPDATE`, placeID).Scan(&createdBy)
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.ErrNotFound
	}
	if err != nil {
		return fmt.Errorf("блокировка заведения при правке: %w", err)
	}
	if createdBy != userID {
		return domain.ErrNotFound
	}
	foreign, err := placeForeignContent(ctx, tx, placeID, userID)
	if err != nil {
		return err
	}
	if foreign > 0 {
		return domain.ErrForeignContent
	}
	var lat, lon *float64
	hasPoint := point != nil
	if point != nil {
		lat, lon = &point.Lat, &point.Lon
	}
	tag, err := tx.Exec(ctx, `UPDATE places SET
		name = coalesce($3, name),
		address = coalesce($4, address),
		city_id = coalesce($5, city_id),
		lat = CASE WHEN $6 THEN $7 ELSE lat END,
		lon = CASE WHEN $6 THEN $8 ELSE lon END
		WHERE id = $1 AND created_by = $2 AND hidden_at IS NULL`,
		placeID, userID, name, address, cityID, hasPoint, lat, lon)
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23503" {
			return domain.ValidationError(domain.ErrCityNotFound)
		}
		return fmt.Errorf("обновление заведения: %w", err)
	}
	if err := affected(tag, nil); err != nil {
		return err
	}
	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("фиксация правки заведения: %w", err)
	}
	return nil
}

func (s *Store) DeletePlace(ctx context.Context, placeID, userID int64) error {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return fmt.Errorf("начало транзакции удаления заведения: %w", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()
	var createdBy int64
	err = tx.QueryRow(ctx, `SELECT created_by FROM places WHERE id = $1 AND hidden_at IS NULL FOR UPDATE`, placeID).Scan(&createdBy)
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.ErrNotFound
	}
	if err != nil {
		return fmt.Errorf("блокировка заведения при удалении: %w", err)
	}
	if createdBy != userID {
		return domain.ErrNotFound
	}
	foreign, err := placeForeignContent(ctx, tx, placeID, userID)
	if err != nil {
		return err
	}
	if foreign > 0 {
		return domain.ErrForeignContent
	}
	dishRows, err := tx.Query(ctx, `SELECT id FROM dishes WHERE place_id = $1`, placeID)
	if err != nil {
		return fmt.Errorf("выборка блюд заведения при удалении: %w", err)
	}
	var dishIDs []int64
	for dishRows.Next() {
		var dishID int64
		if err := dishRows.Scan(&dishID); err != nil {
			dishRows.Close()
			return fmt.Errorf("чтение блюда заведения при удалении: %w", err)
		}
		dishIDs = append(dishIDs, dishID)
	}
	if err := dishRows.Err(); err != nil {
		dishRows.Close()
		return fmt.Errorf("обход блюд заведения при удалении: %w", err)
	}
	dishRows.Close()
	if len(dishIDs) > 0 {
		if _, err := tx.Exec(ctx, `DELETE FROM dish_ratings WHERE dish_id = ANY($1::bigint[])`, dishIDs); err != nil {
			return fmt.Errorf("удаление оценок блюд при удалении заведения: %w", err)
		}
		if _, err := tx.Exec(ctx, `DELETE FROM reports WHERE target_kind = 'dish' AND target_id = ANY($1::bigint[])`, dishIDs); err != nil {
			return fmt.Errorf("удаление жалоб на блюда при удалении заведения: %w", err)
		}
	}
	if _, err := tx.Exec(ctx, `DELETE FROM dishes WHERE place_id = $1`, placeID); err != nil {
		return fmt.Errorf("удаление блюд при удалении заведения: %w", err)
	}
	if _, err := tx.Exec(ctx, `DELETE FROM place_ratings WHERE place_id = $1`, placeID); err != nil {
		return fmt.Errorf("удаление оценок при удалении заведения: %w", err)
	}
	if _, err := tx.Exec(ctx, `DELETE FROM saved_places WHERE place_id = $1`, placeID); err != nil {
		return fmt.Errorf("удаление сохранений при удалении заведения: %w", err)
	}
	if _, err := tx.Exec(ctx, `DELETE FROM rating_reminders WHERE place_id = $1`, placeID); err != nil {
		return fmt.Errorf("удаление напоминаний при удалении заведения: %w", err)
	}
	if _, err := tx.Exec(ctx, `DELETE FROM reports WHERE target_kind = 'place' AND target_id = $1`, placeID); err != nil {
		return fmt.Errorf("удаление жалоб при удалении заведения: %w", err)
	}
	if _, err := tx.Exec(ctx, `UPDATE places SET merged_into = NULL WHERE merged_into = $1`, placeID); err != nil {
		return fmt.Errorf("отвязка объединённых заведений при удалении: %w", err)
	}
	tag, err := tx.Exec(ctx, `DELETE FROM places WHERE id = $1`, placeID)
	if err != nil {
		return fmt.Errorf("удаление заведения: %w", err)
	}
	if tag.RowsAffected() != 1 {
		return domain.ErrNotFound
	}
	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("фиксация удаления заведения: %w", err)
	}
	return nil
}

func notFound(err error) error {
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.ErrNotFound
	}
	return err
}
