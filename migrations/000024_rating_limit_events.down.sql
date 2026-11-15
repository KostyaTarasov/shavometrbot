BEGIN;

DROP INDEX analytics_events_rating_created_idx;
DELETE FROM analytics_events WHERE event = 'rating_created';

COMMIT;
