CREATE TABLE IF NOT EXISTS ddd_projection_failures (
    projection TEXT NOT NULL,
    position INTEGER NOT NULL,
    event_id TEXT NOT NULL,
    attempts INTEGER NOT NULL DEFAULT 0,
    error TEXT NOT NULL,
    failed_at DATETIME NOT NULL,
    PRIMARY KEY (projection, position)
);