CREATE TABLE [ddd_projection_checkpoints] (
    [projection] NVARCHAR(255) NOT NULL PRIMARY KEY,
    [position] BIGINT NOT NULL DEFAULT 0,
    [lease_owner] NVARCHAR(255) NOT NULL DEFAULT '',
    [lease_until] DATETIME2(6) NULL,
    [updated_at] DATETIME2(6) NOT NULL DEFAULT SYSUTCDATETIME()
);