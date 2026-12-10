IF OBJECT_ID('authz_roles','U') IS NULL CREATE TABLE authz_roles (
    id BIGINT IDENTITY(1,1) PRIMARY KEY,
    tenant_id VARCHAR(64) NOT NULL,
    code VARCHAR(128) NOT NULL,
    name VARCHAR(255) NOT NULL DEFAULT '',
    CONSTRAINT uk_authz_role UNIQUE (tenant_id, code)
);

IF OBJECT_ID('authz_permissions','U') IS NULL CREATE TABLE authz_permissions (
    id BIGINT IDENTITY(1,1) PRIMARY KEY,
    tenant_id VARCHAR(64) NOT NULL,
    resource_type VARCHAR(128) NOT NULL,
    action VARCHAR(128) NOT NULL,
    effect VARCHAR(8) NOT NULL DEFAULT 'allow',
    condition_json NVARCHAR(MAX) NULL,
    fields_json NVARCHAR(MAX) NULL,
    version BIGINT NOT NULL DEFAULT 1
);

IF OBJECT_ID('authz_role_permissions','U') IS NULL CREATE TABLE authz_role_permissions (
    role_id BIGINT NOT NULL,
    permission_id BIGINT NOT NULL,
    PRIMARY KEY (role_id, permission_id)
);

IF OBJECT_ID('authz_subject_roles','U') IS NULL CREATE TABLE authz_subject_roles (
    tenant_id VARCHAR(64) NOT NULL,
    subject_type VARCHAR(32) NOT NULL,
    subject_id VARCHAR(128) NOT NULL,
    role_id BIGINT NOT NULL,
    PRIMARY KEY (tenant_id, subject_type, subject_id, role_id)
);

IF OBJECT_ID('authz_role_inheritance','U') IS NULL CREATE TABLE authz_role_inheritance (
    parent_role_id BIGINT NOT NULL,
    child_role_id BIGINT NOT NULL,
    PRIMARY KEY (parent_role_id, child_role_id)
);

IF OBJECT_ID('authz_resource_grants','U') IS NULL CREATE TABLE authz_resource_grants (
    id BIGINT IDENTITY(1,1) PRIMARY KEY,
    tenant_id VARCHAR(64) NOT NULL,
    subject_type VARCHAR(32) NOT NULL,
    subject_id VARCHAR(128) NOT NULL,
    resource_type VARCHAR(128) NOT NULL,
    resource_id VARCHAR(128) NOT NULL,
    action VARCHAR(128) NOT NULL,
    CONSTRAINT uk_authz_grant UNIQUE (tenant_id, subject_type, subject_id, resource_type, resource_id, action)
);

IF OBJECT_ID('authz_audit_log','U') IS NULL CREATE TABLE authz_audit_log (
    id BIGINT IDENTITY(1,1) PRIMARY KEY,
    decision_id VARCHAR(64) NOT NULL,
    request_id VARCHAR(64) NOT NULL DEFAULT '',
    tenant_id VARCHAR(64) NOT NULL,
    subject_id VARCHAR(128) NOT NULL,
    resource_type VARCHAR(128) NOT NULL,
    resource_id VARCHAR(128) NOT NULL,
    action VARCHAR(128) NOT NULL,
    allow_flag BIT NOT NULL,
    reason VARCHAR(512) NOT NULL DEFAULT '',
    policy_version VARCHAR(64) NOT NULL DEFAULT '',
    created_at DATETIME2 NOT NULL DEFAULT SYSUTCDATETIME()
);

IF NOT EXISTS (SELECT 1 FROM sys.indexes WHERE name='idx_authz_permission' AND object_id=OBJECT_ID('authz_permissions'))
    CREATE INDEX idx_authz_permission ON authz_permissions (tenant_id, resource_type, action);
IF NOT EXISTS (SELECT 1 FROM sys.indexes WHERE name='idx_authz_grant_resource' AND object_id=OBJECT_ID('authz_resource_grants'))
    CREATE INDEX idx_authz_grant_resource ON authz_resource_grants (tenant_id, resource_type, resource_id, action);
IF NOT EXISTS (SELECT 1 FROM sys.indexes WHERE name='idx_authz_audit_tenant' AND object_id=OBJECT_ID('authz_audit_log'))
    CREATE INDEX idx_authz_audit_tenant ON authz_audit_log (tenant_id, created_at);
