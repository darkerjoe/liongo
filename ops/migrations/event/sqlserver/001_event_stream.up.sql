CREATE TABLE [ddd_event_stream] (
    [position] BIGINT IDENTITY(1,1) NOT NULL PRIMARY KEY,
    [event_id] VARCHAR(36) NOT NULL,
    [stream] NVARCHAR(255) NOT NULL,
    [stream_version] BIGINT NOT NULL,
    [root_id] NVARCHAR(128) NOT NULL,
    [root_type] NVARCHAR(128) NOT NULL,
    [root_version] BIGINT NOT NULL DEFAULT 0,
    [event_type] NVARCHAR(255) NOT NULL,
    [schema_version] INT NOT NULL DEFAULT 1,
    [payload] NVARCHAR(MAX) NOT NULL,
    [metadata] NVARCHAR(MAX) NULL,
    [occurred_at] DATETIME2(6) NOT NULL,
    [created_at] DATETIME2(6) NOT NULL DEFAULT SYSUTCDATETIME(),
    CONSTRAINT [uk_ddd_event_stream_event_id] UNIQUE ([event_id]),
    CONSTRAINT [uk_ddd_event_stream_stream_version] UNIQUE ([stream], [stream_version])
);
CREATE INDEX [idx_ddd_event_stream_stream] ON [ddd_event_stream] ([stream], [stream_version]);
CREATE INDEX [idx_ddd_event_stream_root] ON [ddd_event_stream] ([root_type], [root_id], [root_version]);