package postgres

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/KostyaTarasov/shavometrbot/internal/domain"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

const defaultMaxConns = 8

type Store struct{ pool *pgxpool.Pool }

func parsePoolConfig(url string) (*pgxpool.Config, error) {
	cfg, err := pgxpool.ParseConfig(url)
	if err != nil {
		return nil, fmt.Errorf("некорректный адрес PostgreSQL: %w", err)
	}
	if !strings.Contains(url, "pool_max_conns") {
		cfg.MaxConns = defaultMaxConns
	}
	return cfg, nil
}

func Open(ctx context.Context, url string) (*Store, error) {
	cfg, err := parsePoolConfig(url)
	if err != nil {
		return nil, err
	}
	pool, err := pgxpool.NewWithConfig(ctx, cfg)
	if err != nil {
		return nil, fmt.Errorf("не удалось подключиться к PostgreSQL: %w", err)
	}
	if err := pool.Ping(ctx); err != nil {
		pool.Close()
		return nil, fmt.Errorf("проверка подключения к PostgreSQL завершилась ошибкой: %w", err)
	}
	return &Store{pool: pool}, nil
}

func (s *Store) Close() { s.pool.Close() }

func (s *Store) UpsertUser(ctx context.Context, u domain.User, lang domain.Lang, source string, now time.Time) (domain.Lang, bool, error) {
	if lang == "" {
		lang = domain.LangRU
	}
	var saved domain.Lang
	var created bool
	err := s.pool.QueryRow(ctx, `WITH saved AS (
		INSERT INTO users (telegram_id, username, first_name, lang, created_at, last_seen_at, acquisition_source)
		VALUES ($1, $2, $3, $4, $5, $5, $6)
		ON CONFLICT (telegram_id) DO UPDATE SET username = EXCLUDED.username, first_name = EXCLUDED.first_name,
			lang = CASE WHEN users.lang_manual THEN users.lang ELSE EXCLUDED.lang END,
			last_seen_at = GREATEST(users.last_seen_at, EXCLUDED.last_seen_at)
		RETURNING telegram_id, lang, (xmax = 0) AS created
	), activity AS (
		INSERT INTO user_activity (day, telegram_id)
		SELECT $7::date, telegram_id FROM saved
		ON CONFLICT DO NOTHING
	)
	SELECT lang, created FROM saved`, u.ID, u.Username, u.FirstName, string(lang), now, source, now).Scan(&saved, &created)
	return saved, created, err
}

func (s *Store) UserLang(ctx context.Context, userID int64) (domain.Lang, bool, error) {
	var lang string
	err := s.pool.QueryRow(ctx, `SELECT lang FROM users WHERE telegram_id = $1`, userID).Scan(&lang)
	if errors.Is(err, pgx.ErrNoRows) {
		return "", false, nil
	}
	if err != nil {
		return "", false, err
	}
	return domain.Lang(lang), true, nil
}

func (s *Store) SetUserLang(ctx context.Context, userID int64, lang domain.Lang) error {
	tag, err := s.pool.Exec(ctx, `UPDATE users SET lang = $2, lang_manual = TRUE WHERE telegram_id = $1`, userID, string(lang))
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return domain.ErrNotFound
	}
	return nil
}

func (s *Store) WidgetState(ctx context.Context, userID int64) (domain.WidgetStatus, *time.Time, error) {
	var status int16
	var checkedAt *time.Time
	err := s.pool.QueryRow(ctx, `SELECT widget_status, widget_checked_at FROM users WHERE telegram_id = $1`, userID).Scan(&status, &checkedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.WidgetUnknown, nil, nil
	}
	if err != nil {
		return domain.WidgetUnknown, nil, err
	}
	return domain.WidgetStatus(status), checkedAt, nil
}

func (s *Store) SetWidgetState(ctx context.Context, userID int64, status domain.WidgetStatus, checkedAt *time.Time) error {
	tag, err := s.pool.Exec(ctx, `UPDATE users SET widget_status = $2, widget_checked_at = $3 WHERE telegram_id = $1`, userID, int16(status), checkedAt)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return domain.ErrNotFound
	}
	return nil
}

func (s *Store) Dialog(ctx context.Context, userID int64) (domain.Dialog, error) {
	var d domain.Dialog
	var step string
	var lat, lon, lastLat, lastLon *float64
	err := s.pool.QueryRow(ctx, `SELECT step, city_id, city_name, country_code, lat, lon,
			address, place_name, target_id, dish_name, rate_place, last_lat, last_lon
		FROM user_dialogs WHERE user_id = $1`, userID).Scan(
		&step, &d.City.ID, &d.City.Name, &d.City.CountryCode, &lat, &lon,
		&d.Address, &d.PlaceName, &d.TargetID, &d.DishName, &d.RatePlace, &lastLat, &lastLon,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.Dialog{}, nil
	}
	if err != nil {
		return domain.Dialog{}, err
	}
	d.Step = domain.Step(step)
	if lat != nil && lon != nil {
		d.Point = &domain.Point{Lat: *lat, Lon: *lon}
	}
	if lastLat != nil && lastLon != nil {
		d.LastPoint = &domain.Point{Lat: *lastLat, Lon: *lastLon}
	}
	return d, nil
}

func (s *Store) SaveDialog(ctx context.Context, userID int64, d domain.Dialog, now time.Time) error {
	var lat, lon, lastLat, lastLon *float64
	if d.Point != nil {
		lat, lon = &d.Point.Lat, &d.Point.Lon
	}
	if d.LastPoint != nil {
		lastLat, lastLon = &d.LastPoint.Lat, &d.LastPoint.Lon
	}
	_, err := s.pool.Exec(ctx, `INSERT INTO user_dialogs (
			user_id, step, city_id, city_name, country_code, lat, lon,
			address, place_name, target_id, dish_name, rate_place, last_lat, last_lon, updated_at
		) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15)
		ON CONFLICT (user_id) DO UPDATE SET
			step = EXCLUDED.step,
			city_id = EXCLUDED.city_id,
			city_name = EXCLUDED.city_name,
			country_code = EXCLUDED.country_code,
			lat = EXCLUDED.lat,
			lon = EXCLUDED.lon,
			address = EXCLUDED.address,
			place_name = EXCLUDED.place_name,
			target_id = EXCLUDED.target_id,
			dish_name = EXCLUDED.dish_name,
			rate_place = EXCLUDED.rate_place,
			last_lat = EXCLUDED.last_lat,
			last_lon = EXCLUDED.last_lon,
			updated_at = EXCLUDED.updated_at`,
		userID, string(d.Step), d.City.ID, d.City.Name, d.City.CountryCode, lat, lon,
		d.Address, d.PlaceName, d.TargetID, d.DishName, d.RatePlace, lastLat, lastLon, now)
	return err
}

func (s *Store) DeleteUser(ctx context.Context, userID int64) error {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	epoch := time.Unix(0, 0).UTC()
	if _, err := tx.Exec(ctx, `INSERT INTO users (telegram_id, username, first_name, created_at, last_seen_at)
		VALUES (0, 'system', 'System', $1, $1)
		ON CONFLICT (telegram_id) DO NOTHING`, epoch); err != nil {
		return err
	}
	for _, q := range []string{
		`UPDATE places SET created_by = 0 WHERE created_by = $1`,
		`UPDATE dishes SET created_by = 0 WHERE created_by = $1`,
		`UPDATE dishes SET price_updated_by = 0 WHERE price_updated_by = $1`,
		`DELETE FROM place_ratings WHERE user_id = $1`,
		`DELETE FROM dish_ratings WHERE user_id = $1`,
		`DELETE FROM analytics_events WHERE user_id = $1`,
		`DELETE FROM users WHERE telegram_id = $1`,
	} {
		if _, err := tx.Exec(ctx, q, userID); err != nil {
			return err
		}
	}
	return tx.Commit(ctx)
}

func (s *Store) AuthorProfile(ctx context.Context, userID int64) (domain.AuthorProfile, error) {
	var prof domain.AuthorProfile
	err := s.pool.QueryRow(ctx, `SELECT u.public_name,
			(SELECT count(*) FROM place_ratings pr JOIN places p ON p.id = pr.place_id WHERE pr.user_id = $1 AND p.hidden_at IS NULL) +
			(SELECT count(*) FROM dish_ratings dr JOIN dishes d ON d.id = dr.dish_id JOIN places p ON p.id = d.place_id WHERE dr.user_id = $1 AND d.hidden_at IS NULL AND p.hidden_at IS NULL),
			(SELECT count(*) FROM places WHERE created_by = $1 AND hidden_at IS NULL),
			(SELECT count(*) FROM user_cities WHERE user_id = $1),
			(SELECT count(*) FROM (
				SELECT DISTINCT ON (pr.place_id) pr.user_id
				FROM place_ratings pr
				JOIN places p ON p.id = pr.place_id
				WHERE p.hidden_at IS NULL
				ORDER BY pr.place_id, pr.created_at ASC, pr.user_id ASC
			) first_raters WHERE first_raters.user_id = $1),
			(SELECT count(*) FROM saved_places sp JOIN places p ON p.id = sp.place_id WHERE sp.user_id = $1 AND p.hidden_at IS NULL)
		FROM users u
		WHERE u.telegram_id = $1`, userID).Scan(
		&prof.PublicName, &prof.RatingsCount, &prof.PlacesAdded,
		&prof.CitiesVisited, &prof.PioneeredCount, &prof.SavedCount,
	)
	return prof, notFound(err)
}

func (s *Store) TogglePublicName(ctx context.Context, userID int64) (bool, error) {
	var enabled bool
	err := s.pool.QueryRow(ctx, `UPDATE users SET public_name = NOT public_name WHERE telegram_id = $1 RETURNING public_name`, userID).Scan(&enabled)
	return enabled, notFound(err)
}
