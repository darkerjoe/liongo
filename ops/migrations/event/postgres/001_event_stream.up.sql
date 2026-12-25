CREATE TABLE IF NOT EXISTS ddd_event_stream (
    position BIGSERIAL PRIMARY KEY,
    event_id VARCHAR(36) NOT NULL,
    stream VARCHAR(255) NOT NULL,
    stream_version BIGINT NOT NULL,
    root_id VARCHAR(128) NOT NULL,
    root_type VARCHAR(128) NOT NULL,
    root_version BIGINT NOT NULL DEFAULT 0,
    event_type VARCHAR(255) NOT NULL,
    schema_version INT NOT NULL DEFAULT 1,
    payload JSONB NOT NULL,
    metadata JSONB NULL,
    occurred_at TIMESTAMPTZ NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CONSTRAINT uk_ddd_event_stream_event_id UNIQUE (event_id),
    CONSTRAINT uk_ddd_event_stream_stream_version UNIQUE (stream, stream_version)
);
CREATE INDEX IF NOT EXISTS idx_ddd_event_stream_stream ON ddd_event_stream (stream, stream_version);
CREATE INDEX IF NOT EXISTS idx_ddd_event_stream_root ON ddd_event_stream (root_type, root_id, root_version);
