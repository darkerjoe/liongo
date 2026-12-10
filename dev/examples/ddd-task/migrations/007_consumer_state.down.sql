ALTER TABLE ddd_consumer_events
    DROP KEY idx_ddd_consumer_events_status,
    DROP COLUMN status,
    DROP COLUMN updated_at,
    DROP COLUMN last_error;
