package postgres

import (
	"context"
	"fmt"
	"time"

	"github.com/KostyaTarasov/shavometrbot/internal/domain"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Store struct{ pool *pgxpool.Pool }

func Open(ctx context.Context, url string) (*Store, error) {
	pool, err := pgxpool.New(ctx, url)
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

func (s *Store) UpsertUser(ctx context.Context, u domain.User, lang domain.Lang, source string, now time.Time) (domain.Lang, error) {
	if lang == "" {
		lang = domain.LangRU
	}
	var saved domain.Lang
	err := s.pool.QueryRow(ctx, `WITH saved AS (
		INSERT INTO users (telegram_id, username, first_name, lang, created_at, last_seen_at, acquisition_source)
		VALUES ($1, $2, $3, $4, $5, $5, $6)
		ON CONFLICT (telegram_id) DO UPDATE SET username = EXCLUDED.username, first_name = EXCLUDED.first_name,
			lang = CASE WHEN users.lang_manual THEN users.lang ELSE EXCLUDED.lang END,
			last_seen_at = GREATEST(users.last_seen_at, EXCLUDED.last_seen_at)
		RETURNING telegram_id, lang
	), activity AS (
		INSERT INTO user_activity (day, telegram_id)
		SELECT $7::date, telegram_id FROM saved
		ON CONFLICT DO NOTHING
	)
	SELECT lang FROM saved`, u.ID, u.Username, u.FirstName, string(lang), now, source, now).Scan(&saved)
	return saved, err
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
