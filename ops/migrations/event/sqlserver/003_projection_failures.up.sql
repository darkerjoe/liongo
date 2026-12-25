CREATE TABLE [ddd_projection_failures] (
    [projection] NVARCHAR(255) NOT NULL,
    [position] BIGINT NOT NULL,
    [event_id] VARCHAR(36) NOT NULL,
    [attempts] INT NOT NULL DEFAULT 0,
    [error] NVARCHAR(MAX) NOT NULL,
    [failed_at] DATETIME2(6) NOT NULL,
    PRIMARY KEY ([projection], [position])
);