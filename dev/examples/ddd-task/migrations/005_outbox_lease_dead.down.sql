ALTER TABLE ddd_event_outbox
    DROP KEY idx_ddd_event_outbox_claim,
    DROP COLUMN locked_by,
    DROP COLUMN locked_until,
    DROP COLUMN next_attempt_at;

DROP TABLE IF EXISTS ddd_event_outbox_dead;
