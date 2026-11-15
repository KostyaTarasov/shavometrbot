BEGIN;

INSERT INTO analytics_events (user_id, event, created_at)
SELECT user_id, 'rating_created', created_at
FROM place_ratings
WHERE created_at >= CURRENT_TIMESTAMP - INTERVAL '24 hours'
UNION ALL
SELECT user_id, 'rating_created', created_at
FROM dish_ratings
WHERE created_at >= CURRENT_TIMESTAMP - INTERVAL '24 hours';

CREATE INDEX analytics_events_rating_created_idx ON analytics_events (user_id, created_at)
    WHERE event = 'rating_created';

COMMIT;
