CREATE TABLE IF NOT EXISTS ddd_projection_checkpoints (
    projection VARCHAR(255) PRIMARY KEY,
    position BIGINT NOT NULL DEFAULT 0,
    lease_owner VARCHAR(255) NOT NULL DEFAULT '',
    lease_until TIMESTAMPTZ NULL,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
