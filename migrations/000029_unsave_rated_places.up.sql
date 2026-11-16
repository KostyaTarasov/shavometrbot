DELETE FROM saved_places sp USING place_ratings pr WHERE pr.place_id = sp.place_id AND pr.user_id = sp.user_id;
