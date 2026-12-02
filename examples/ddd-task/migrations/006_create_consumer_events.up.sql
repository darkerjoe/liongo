CREATE TABLE IF NOT EXISTS ddd_consumer_events (
    consumer VARCHAR(128) NOT NULL,
    event_id BIGINT NOT NULL,
    event_name VARCHAR(128) NOT NULL DEFAULT '',
    processed_at DATETIME NOT NULL,
    PRIMARY KEY (consumer, event_id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;
