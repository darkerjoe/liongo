ALTER TABLE ddd_consumer_events
    ADD COLUMN status VARCHAR(16) NOT NULL DEFAULT 'processed',
    ADD COLUMN updated_at DATETIME NULL,
    ADD COLUMN last_error TEXT NULL,
    ADD KEY idx_ddd_consumer_events_status (status, updated_at);
