CREATE TABLE IF NOT EXISTS ddd_event_outbox (
    id BIGINT NOT NULL AUTO_INCREMENT,
    event_name VARCHAR(128) NOT NULL,
    payload TEXT NOT NULL,
    occurred_at DATETIME NOT NULL,
    published_at DATETIME NULL,
    attempts INT NOT NULL DEFAULT 0,
    last_error TEXT NULL,
    PRIMARY KEY (id),
    KEY idx_ddd_event_outbox_pending (published_at)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;
