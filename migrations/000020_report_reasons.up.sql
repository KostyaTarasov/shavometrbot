ALTER TABLE reports
    ADD COLUMN reason TEXT NOT NULL DEFAULT 'wrong_info'
    CHECK (reason IN ('closed', 'duplicate', 'wrong_info', 'inappropriate'));
