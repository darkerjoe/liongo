ALTER TABLE ddd_event_outbox
    ADD COLUMN locked_by VARCHAR(64) NULL,
    ADD COLUMN locked_until DATETIME NULL,
    ADD COLUMN next_attempt_at DATETIME NULL,
    ADD KEY idx_ddd_event_outbox_claim (published_at, locked_until, next_attempt_at);

CREATE TABLE IF NOT EXISTS ddd_event_outbox_dead (
    id BIGINT NOT NULL,
    event_name VARCHAR(128) NOT NULL,
    payload TEXT NOT NULL,
    occurred_at DATETIME NOT NULL,
    attempts INT NOT NULL,
    last_error TEXT NULL,
    failed_at DATETIME NOT NULL,
    PRIMARY KEY (id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;
