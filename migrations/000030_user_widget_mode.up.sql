ALTER TABLE users
    ADD COLUMN widget_mode SMALLINT NOT NULL DEFAULT 0 CHECK (widget_mode IN (-1, 0, 1));
