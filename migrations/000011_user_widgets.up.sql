ALTER TABLE users
    ADD COLUMN widget_status SMALLINT NOT NULL DEFAULT 0 CHECK (widget_status IN (-1, 0, 1)),
    ADD COLUMN widget_checked_at TIMESTAMPTZ;
