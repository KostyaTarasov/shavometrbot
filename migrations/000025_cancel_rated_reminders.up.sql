DELETE FROM rating_reminders rr
USING place_ratings r
WHERE r.user_id = rr.user_id AND r.place_id = rr.place_id;
