CREATE TABLE IF NOT EXISTS ddd_projection_checkpoints (
    projection TEXT PRIMARY KEY,
    position INTEGER NOT NULL DEFAULT 0,
    lease_owner TEXT NOT NULL DEFAULT '',
    lease_until DATETIME NULL,
    updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
);