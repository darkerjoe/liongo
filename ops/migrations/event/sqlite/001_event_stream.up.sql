CREATE TABLE IF NOT EXISTS ddd_event_stream (
    position INTEGER PRIMARY KEY AUTOINCREMENT,
    event_id TEXT NOT NULL UNIQUE,
    stream TEXT NOT NULL,
    stream_version INTEGER NOT NULL,
    root_id TEXT NOT NULL,
    root_type TEXT NOT NULL,
    root_version INTEGER NOT NULL DEFAULT 0,
    event_type TEXT NOT NULL,
    schema_version INTEGER NOT NULL DEFAULT 1,
    payload TEXT NOT NULL,
    metadata TEXT NULL,
    occurred_at DATETIME NOT NULL,
    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    UNIQUE (stream, stream_version)
);
CREATE INDEX IF NOT EXISTS idx_ddd_event_stream_stream ON ddd_event_stream (stream, stream_version);
CREATE INDEX IF NOT EXISTS idx_ddd_event_stream_root ON ddd_event_stream (root_type, root_id, root_version);