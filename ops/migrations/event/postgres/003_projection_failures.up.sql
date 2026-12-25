CREATE TABLE IF NOT EXISTS ddd_projection_failures (
    projection VARCHAR(255) NOT NULL,
    position BIGINT NOT NULL,
    event_id VARCHAR(36) NOT NULL,
    attempts INT NOT NULL DEFAULT 0,
    error TEXT NOT NULL,
    failed_at TIMESTAMPTZ NOT NULL,
    PRIMARY KEY (projection, position)
);
