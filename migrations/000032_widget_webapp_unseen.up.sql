ALTER TABLE users
    ADD COLUMN webapp_version TEXT NOT NULL DEFAULT '',
    ADD COLUMN widget_unseen_fallback BOOLEAN NOT NULL DEFAULT FALSE;
