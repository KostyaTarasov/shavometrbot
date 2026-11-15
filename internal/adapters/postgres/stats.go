package postgres

import (
	"context"
	"time"

	"github.com/KostyaTarasov/shavometrbot/internal/domain"
)

func (s *Store) RecordEvent(ctx context.Context, userID int64, event, detail string, flag bool, now time.Time) error {
	_, err := s.pool.Exec(ctx, `INSERT INTO analytics_events (user_id, event, detail, flag, created_at)
		VALUES ($1, $2, $3, $4, $5)`, userID, event, detail, flag, now)
	return err
}

func (s *Store) DeleteHistoryBefore(ctx context.Context, before time.Time) error {
	_, err := s.pool.Exec(ctx, `WITH events AS (
			DELETE FROM analytics_events WHERE created_at < $1
		), activity AS (
			DELETE FROM user_activity WHERE day < $2::date
		)
		DELETE FROM reports WHERE created_at < $1`, before, before)
	return err
}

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
	), events AS (
		SELECT count(DISTINCT user_id) FILTER (WHERE event = 'card_opened' AND user_id > 0) AS card_users7,
			count(*) FILTER (WHERE event = 'catalog_search') AS searches7,
			count(*) FILTER (WHERE event = 'catalog_search' AND flag) AS empty_searches7,
			count(*) FILTER (WHERE event = 'rating_saved' AND detail = 'widget') AS ratings_widget7,
			count(*) FILTER (WHERE event = 'rating_saved' AND detail = 'button') AS ratings_button7,
			count(*) FILTER (WHERE event = 'widget_sent') AS widgets_sent7,
			count(*) FILTER (WHERE event = 'widget_seen') AS widgets_seen7,
			count(*) FILTER (WHERE event = 'widget_fallback') AS widgets_fallback7,
			count(*) FILTER (WHERE event = 'deep_link_opened') AS deep_links7,
			count(*) FILTER (WHERE event = 'deep_link_opened' AND flag) AS deep_links_new7,
			count(*) FILTER (WHERE event = 'inline_chosen') AS inline_chosen7
		FROM analytics_events
		WHERE created_at >= $4
	), sources AS (
		SELECT acquisition_source, count(*) AS n
		FROM users
		WHERE created_at >= $4 AND telegram_id > 0
		GROUP BY acquisition_source
		ORDER BY n DESC, acquisition_source
		LIMIT 5
	)
	SELECT total, new7, previous_new7, active_today, active7, previous_active7,
		(SELECT count(*) FROM users u
			WHERE u.telegram_id > 0 AND u.created_at >= $5 AND u.created_at < $4
				AND EXISTS (
					SELECT 1 FROM user_activity ua
					WHERE ua.telegram_id = u.telegram_id AND ua.day BETWEEN $2::date AND $1::date
				)),
		(SELECT count(*) FROM places WHERE created_at >= $4 AND created_by > 0),
		(SELECT count(*) FROM dishes WHERE created_at >= $4 AND created_by > 0),
		(SELECT count(*) FROM place_ratings WHERE created_at >= $4) +
			(SELECT count(*) FROM dish_ratings WHERE created_at >= $4),
		(SELECT count(*) FROM (
			SELECT user_id FROM place_ratings WHERE user_id > 0
			UNION
			SELECT user_id FROM dish_ratings WHERE user_id > 0
		) raters),
		(SELECT count(*) FROM (
			SELECT p.id
			FROM places p
			JOIN place_ratings pr ON pr.place_id = p.id
			WHERE p.hidden_at IS NULL
			GROUP BY p.id
			HAVING count(*) >= 3
		) trusted),
		card_users7,
		(SELECT count(*) FROM (
			SELECT user_id FROM analytics_events WHERE created_at >= $4 AND event = 'card_opened' AND user_id > 0
			INTERSECT
			SELECT user_id FROM analytics_events WHERE created_at >= $4 AND event = 'rating_saved' AND user_id > 0
		) card_raters),
		searches7, empty_searches7,
		ratings_widget7, ratings_button7,
		widgets_sent7, widgets_seen7, widgets_fallback7,
		deep_links7, deep_links_new7, inline_chosen7,
		ARRAY(SELECT acquisition_source FROM sources ORDER BY n DESC, acquisition_source),
		ARRAY(SELECT n FROM sources ORDER BY n DESC, acquisition_source)
	FROM totals CROSS JOIN activity CROSS JOIN events`, today, weekStart, previousWeekStart, weekStart, previousWeekStart).Scan(
		&stats.Total, &stats.New7, &stats.PreviousNew7,
		&stats.ActiveToday, &stats.Active7, &stats.PreviousActive7,
		&stats.Retained7,
		&stats.Places7, &stats.Dishes7, &stats.Ratings7,
		&stats.RatersTotal, &stats.TrustedPlaces,
		&stats.CardUsers7, &stats.CardRaters7,
		&stats.Searches7, &stats.EmptySearches7,
		&stats.RatingsWidget7, &stats.RatingsButton7,
		&stats.WidgetsSent7, &stats.WidgetsSeen7, &stats.WidgetsFallback7,
		&stats.DeepLinks7, &stats.DeepLinksNew7, &stats.InlineChosen7,
		&sources, &counts)
	if err != nil {
		return domain.UserStats{}, err
	}
	for i, name := range sources {
		stats.Sources = append(stats.Sources, domain.SourceCount{Name: name, Users: counts[i]})
	}
	return stats, nil
}
