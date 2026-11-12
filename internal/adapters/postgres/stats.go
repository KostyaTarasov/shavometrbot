package postgres

import (
	"context"
	"time"

	"github.com/KostyaTarasov/shavometrbot/internal/domain"
)

func (s *Store) Stats(ctx context.Context, today, weekStart, previousWeekStart time.Time) (domain.UserStats, error) {
	var stats domain.UserStats
	var sources []string
	var counts []int64
	err := s.pool.QueryRow(ctx, `WITH totals AS (
		SELECT count(*) AS total,
			count(*) FILTER (WHERE created_at >= $4) AS new7,
			count(*) FILTER (WHERE created_at >= $5 AND created_at < $4) AS previous_new7
		FROM users
		WHERE telegram_id > 0
	), activity AS (
		SELECT count(*) FILTER (WHERE day = $1) AS active_today,
			count(DISTINCT telegram_id) FILTER (WHERE day >= $2) AS active7,
			count(DISTINCT telegram_id) FILTER (WHERE day < $2) AS previous_active7
		FROM user_activity
		WHERE day BETWEEN $3::date AND $1::date AND telegram_id > 0
	), sources AS (
		SELECT acquisition_source, count(*) AS n
		FROM users
		WHERE created_at >= $4 AND telegram_id > 0
		GROUP BY acquisition_source
		ORDER BY n DESC, acquisition_source
		LIMIT 5
	)
	SELECT total, new7, previous_new7, active_today, active7, previous_active7,
		(SELECT count(*) FROM places WHERE created_at >= $4 AND created_by > 0),
		(SELECT count(*) FROM dishes WHERE created_at >= $4 AND created_by > 0),
		(SELECT count(*) FROM place_ratings WHERE created_at >= $4) +
			(SELECT count(*) FROM dish_ratings WHERE created_at >= $4),
		ARRAY(SELECT acquisition_source FROM sources ORDER BY n DESC, acquisition_source),
		ARRAY(SELECT n FROM sources ORDER BY n DESC, acquisition_source)
	FROM totals CROSS JOIN activity`, today, weekStart, previousWeekStart, weekStart, previousWeekStart).Scan(
		&stats.Total, &stats.New7, &stats.PreviousNew7,
		&stats.ActiveToday, &stats.Active7, &stats.PreviousActive7,
		&stats.Places7, &stats.Dishes7, &stats.Ratings7, &sources, &counts)
	if err != nil {
		return domain.UserStats{}, err
	}
	for i, name := range sources {
		stats.Sources = append(stats.Sources, domain.SourceCount{Name: name, Users: counts[i]})
	}
	return stats, nil
}
