CREATE TABLE IF NOT EXISTS ddd_task_views (
    id VARCHAR(64) NOT NULL,
    title VARCHAR(128) NOT NULL DEFAULT '',
    status VARCHAR(32) NOT NULL DEFAULT 'todo',
    created_at DATETIME NOT NULL,
    updated_at DATETIME NOT NULL,
    version BIGINT NOT NULL DEFAULT 0,
    PRIMARY KEY (id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

INSERT INTO ddd_task_views (id, title, status, created_at, updated_at, version)
SELECT id, title, status, created_at, updated_at, version
FROM ddd_tasks
WHERE deleted_at IS NULL;
