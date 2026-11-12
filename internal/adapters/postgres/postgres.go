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

func (s *Store) UpsertUser(ctx context.Context, u domain.User, source string, now time.Time) error {
	_, err := s.pool.Exec(ctx, `WITH saved AS (
		INSERT INTO users (telegram_id, username, first_name, created_at, last_seen_at, acquisition_source)
		VALUES ($1, $2, $3, $4, $4, $5)
		ON CONFLICT (telegram_id) DO UPDATE SET username = EXCLUDED.username, first_name = EXCLUDED.first_name,
			last_seen_at = GREATEST(users.last_seen_at, EXCLUDED.last_seen_at)
		RETURNING telegram_id
	)
	INSERT INTO user_activity (day, telegram_id)
	SELECT $6::date, telegram_id FROM saved
	ON CONFLICT DO NOTHING`, u.ID, u.Username, u.FirstName, now, source, now)
	return err
}
