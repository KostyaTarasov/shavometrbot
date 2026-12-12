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

func (s *Store) User(ctx context.Context, userID int64) (domain.User, bool, error) {
	var u domain.User
	var lang string
	err := s.pool.QueryRow(ctx, `SELECT telegram_id, username, first_name, lang FROM users WHERE telegram_id = $1`, userID).
		Scan(&u.ID, &u.Username, &u.FirstName, &lang)
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.User{}, false, nil
	}
	if err != nil {
		return domain.User{}, false, err
	}
	u.LanguageCode = lang
	return u, true, nil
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
	return affected(tag, err)
}

func (s *Store) WidgetState(ctx context.Context, userID int64) (domain.WidgetStatus, *time.Time, bool, string, error) {
	var status int16
	var checkedAt *time.Time
	var unseenFallback bool
	var webAppVersion string
	err := s.pool.QueryRow(ctx, `SELECT widget_status, widget_checked_at, widget_unseen_fallback, webapp_version FROM users WHERE telegram_id = $1`, userID).
		Scan(&status, &checkedAt, &unseenFallback, &webAppVersion)
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.WidgetUnknown, nil, false, "", nil
	}
	if err != nil {
		return domain.WidgetUnknown, nil, false, "", err
	}
	return domain.WidgetStatus(status), checkedAt, unseenFallback, webAppVersion, nil
}

func (s *Store) SetWidgetState(ctx context.Context, userID int64, status domain.WidgetStatus, checkedAt *time.Time, unseenFallback bool) error {
	tag, err := s.pool.Exec(ctx, `UPDATE users SET widget_status = $2, widget_checked_at = $3, widget_unseen_fallback = $4 WHERE telegram_id = $1`, userID, int16(status), checkedAt, unseenFallback)
	return affected(tag, err)
}

func (s *Store) RecordMiniAppOpen(ctx context.Context, userID int64, webAppVersion string, resetUnseen, resetOnVersionUpgrade bool) error {
	tag, err := s.pool.Exec(ctx, `UPDATE users
		SET webapp_version = CASE WHEN $2 <> '' THEN $2 ELSE webapp_version END,
			widget_unseen_fallback = CASE WHEN $3 THEN FALSE ELSE widget_unseen_fallback END,
			widget_status = CASE WHEN $3 AND widget_status = -1 AND (widget_unseen_fallback OR ($4 AND webapp_version <> $2)) THEN 0 ELSE widget_status END,
			widget_checked_at = CASE WHEN $3 AND widget_status = -1 AND (widget_unseen_fallback OR ($4 AND webapp_version <> $2)) THEN NULL ELSE widget_checked_at END
		WHERE telegram_id = $1`, userID, webAppVersion, resetUnseen, resetOnVersionUpgrade)
	return affected(tag, err)
}

func (s *Store) WidgetMode(ctx context.Context, userID int64) (domain.WidgetMode, error) {
	var mode int16
	err := s.pool.QueryRow(ctx, `SELECT widget_mode FROM users WHERE telegram_id = $1`, userID).Scan(&mode)
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.WidgetModeAuto, nil
	}
	if err != nil {
		return domain.WidgetModeAuto, err
	}
	return domain.WidgetMode(mode), nil
}

func (s *Store) SetWidgetMode(ctx context.Context, userID int64, mode domain.WidgetMode) error {
	tag, err := s.pool.Exec(ctx, `UPDATE users SET widget_mode = $2 WHERE telegram_id = $1`, userID, int16(mode))
	return affected(tag, err)
}

func (s *Store) GlobalWidgetMode(ctx context.Context) (domain.WidgetMode, error) {
	var mode int16
	err := s.pool.QueryRow(ctx, `SELECT global_mode FROM widget_settings WHERE id = 1`).Scan(&mode)
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.WidgetModeOff, nil
	}
	if err != nil {
		return domain.WidgetModeOff, err
	}
	return domain.WidgetMode(mode), nil
}

func (s *Store) SetGlobalWidgetMode(ctx context.Context, mode domain.WidgetMode) error {
	tag, err := s.pool.Exec(ctx, `UPDATE widget_settings SET global_mode = $1 WHERE id = 1`, int16(mode))
	return affected(tag, err)
}

func (s *Store) Dialog(ctx context.Context, userID int64) (domain.Dialog, error) {
	var d domain.Dialog
	err := s.pool.QueryRow(ctx, `SELECT step, target_id, dish_name FROM user_dialogs WHERE user_id = $1`, userID).
		Scan(&d.Step, &d.TargetID, &d.DishName)
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.Dialog{}, nil
	}
	if err != nil {
		return domain.Dialog{}, fmt.Errorf("загрузка диалога: %w", err)
	}
	return d, nil
}

func (s *Store) SaveDialog(ctx context.Context, userID int64, d domain.Dialog, now time.Time) error {
	_, err := s.pool.Exec(ctx, `INSERT INTO user_dialogs (user_id, step, target_id, dish_name, updated_at)
  VALUES ($1, $2, $3, $4, $5)
  ON CONFLICT (user_id) DO UPDATE SET step = EXCLUDED.step, target_id = EXCLUDED.target_id,
   dish_name = EXCLUDED.dish_name, updated_at = EXCLUDED.updated_at`,
		userID, string(d.Step), d.TargetID, d.DishName, now)
	if err != nil {
		return fmt.Errorf("сохранение диалога: %w", err)
	}
	return nil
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

func authorBadgeSubquery(userExpr string) string {
	return fmt.Sprintf(`SELECT
		(SELECT count(*) FROM places p WHERE p.created_by = %[1]s AND p.hidden_at IS NULL) AS places_added,
		(SELECT count(*) FROM place_ratings pr
			JOIN places p ON p.id = pr.place_id
			WHERE pr.user_id = %[1]s AND p.hidden_at IS NULL
				AND NOT EXISTS (
					SELECT 1 FROM place_ratings earlier
					WHERE earlier.place_id = pr.place_id
						AND (earlier.created_at < pr.created_at OR (earlier.created_at = pr.created_at AND earlier.user_id < pr.user_id))
				)) AS pioneered_count,
		(SELECT count(*) FROM place_ratings pr JOIN places p ON p.id = pr.place_id
			WHERE pr.user_id = %[1]s AND p.hidden_at IS NULL AND pr.photo_file_id <> '' AND pr.media_hidden_at IS NULL) +
		(SELECT count(*) FROM dish_ratings dr JOIN dishes d ON d.id = dr.dish_id JOIN places p ON p.id = d.place_id
			WHERE dr.user_id = %[1]s AND d.hidden_at IS NULL AND p.hidden_at IS NULL AND dr.photo_file_id <> '' AND dr.media_hidden_at IS NULL) AS photo_reviews_count,
		(SELECT count(*) FROM place_ratings pr JOIN places p ON p.id = pr.place_id
			WHERE pr.user_id = %[1]s AND p.hidden_at IS NULL AND pr.review <> '' AND pr.media_hidden_at IS NULL) +
		(SELECT count(*) FROM dish_ratings dr JOIN dishes d ON d.id = dr.dish_id JOIN places p ON p.id = d.place_id
			WHERE dr.user_id = %[1]s AND d.hidden_at IS NULL AND p.hidden_at IS NULL AND dr.review <> '' AND dr.media_hidden_at IS NULL) AS text_reviews_count,
		(SELECT count(*) FROM dish_ratings dr JOIN dishes d ON d.id = dr.dish_id JOIN places p ON p.id = d.place_id
			WHERE dr.user_id = %[1]s AND d.hidden_at IS NULL AND p.hidden_at IS NULL) AS dish_ratings_count,
		(SELECT count(DISTINCT city_id) FROM (
			SELECT p.city_id FROM place_ratings pr JOIN places p ON p.id = pr.place_id WHERE pr.user_id = %[1]s AND p.hidden_at IS NULL
			UNION
			SELECT p.city_id FROM dish_ratings dr JOIN dishes d ON d.id = dr.dish_id JOIN places p ON p.id = d.place_id WHERE dr.user_id = %[1]s AND d.hidden_at IS NULL AND p.hidden_at IS NULL
		) rated_cities) AS cities_rated_count`, userExpr)
}

func (s *Store) AuthorProfile(ctx context.Context, userID int64) (domain.AuthorProfile, error) {
	var prof domain.AuthorProfile
	var placeRatingsCount int
	err := s.pool.QueryRow(ctx, `SELECT u.public_name,
			(SELECT count(*) FROM place_ratings pr JOIN places p ON p.id = pr.place_id WHERE pr.user_id = $1 AND p.hidden_at IS NULL),
			bp.places_added, bp.pioneered_count, bp.photo_reviews_count, bp.text_reviews_count, bp.dish_ratings_count, bp.cities_rated_count
		FROM users u
		CROSS JOIN LATERAL (`+authorBadgeSubquery("$1")+`) bp
		WHERE u.telegram_id = $1`, userID).Scan(
		&prof.PublicName, &placeRatingsCount,
		&prof.PlacesAdded, &prof.PioneeredCount, &prof.PhotoReviewsCount,
		&prof.TextReviewsCount, &prof.DishRatingsCount, &prof.CitiesRatedCount,
	)
	prof.RatingsCount = placeRatingsCount + prof.DishRatingsCount
	return prof, notFound(err)
}

func (s *Store) TogglePublicName(ctx context.Context, userID int64) (bool, error) {
	var enabled bool
	err := s.pool.QueryRow(ctx, `UPDATE users SET public_name = NOT public_name WHERE telegram_id = $1 RETURNING public_name`, userID).Scan(&enabled)
	return enabled, notFound(err)
}

func (s *Store) SetPublicName(ctx context.Context, userID int64, enabled bool) error {
	tag, err := s.pool.Exec(ctx, `UPDATE users SET public_name = $2 WHERE telegram_id = $1`, userID, enabled)
	if err != nil {
		return fmt.Errorf("сохранение публичности имени: %w", err)
	}
	if tag.RowsAffected() != 1 {
		return domain.ErrNotFound
	}
	return nil
}

func (s *Store) ClaimBadgeNotifications(ctx context.Context, userID int64, mask int16) (int16, error) {
	var claimed int16
	err := s.pool.QueryRow(ctx, `WITH previous AS (
			SELECT badge_notifications FROM users WHERE telegram_id = $1 FOR UPDATE
		)
		UPDATE users u SET badge_notifications = previous.badge_notifications | $2::smallint
		FROM previous
		WHERE u.telegram_id = $1 AND previous.badge_notifications & $2::smallint <> $2::smallint
		RETURNING $2::smallint & ~previous.badge_notifications`, userID, mask).Scan(&claimed)
	if errors.Is(err, pgx.ErrNoRows) {
		return 0, nil
	}
	if err != nil {
		return 0, fmt.Errorf("учёт уведомлений о бейджах: %w", err)
	}
	return claimed, nil
}
