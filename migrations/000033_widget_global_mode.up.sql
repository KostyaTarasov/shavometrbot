CREATE TABLE widget_settings (
    id SMALLINT PRIMARY KEY DEFAULT 1 CHECK (id = 1),
    global_mode SMALLINT NOT NULL DEFAULT -1 CHECK (global_mode IN (-1, 0, 1))
);

INSERT INTO widget_settings (id) VALUES (1);
