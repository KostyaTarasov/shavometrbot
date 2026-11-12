ALTER TABLE users
    ADD COLUMN lang CHAR(2) NOT NULL DEFAULT 'ru' CHECK (lang IN ('ru', 'en', 'ka')),
    ADD COLUMN lang_manual BOOLEAN NOT NULL DEFAULT FALSE;
