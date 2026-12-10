CREATE TABLE IF NOT EXISTS authz_roles (
    id BIGSERIAL PRIMARY KEY,
    tenant_id VARCHAR(64) NOT NULL,
    code VARCHAR(128) NOT NULL,
    name VARCHAR(255) NOT NULL DEFAULT '',
    UNIQUE (tenant_id, code)
);

CREATE TABLE IF NOT EXISTS authz_permissions (
    id BIGSERIAL PRIMARY KEY,
    tenant_id VARCHAR(64) NOT NULL,
    resource_type VARCHAR(128) NOT NULL,
    action VARCHAR(128) NOT NULL,
    effect VARCHAR(8) NOT NULL DEFAULT 'allow',
    condition_json TEXT NULL,
    fields_json TEXT NULL,
    version BIGINT NOT NULL DEFAULT 1
);

CREATE TABLE IF NOT EXISTS authz_role_permissions (
    role_id BIGINT NOT NULL,
    permission_id BIGINT NOT NULL,
    PRIMARY KEY (role_id, permission_id)
);

CREATE TABLE IF NOT EXISTS authz_subject_roles (
    tenant_id VARCHAR(64) NOT NULL,
    subject_type VARCHAR(32) NOT NULL,
    subject_id VARCHAR(128) NOT NULL,
    role_id BIGINT NOT NULL,
    PRIMARY KEY (tenant_id, subject_type, subject_id, role_id)
);

CREATE TABLE IF NOT EXISTS authz_role_inheritance (
    parent_role_id BIGINT NOT NULL,
    child_role_id BIGINT NOT NULL,
    PRIMARY KEY (parent_role_id, child_role_id)
);

CREATE TABLE IF NOT EXISTS authz_resource_grants (
    id BIGSERIAL PRIMARY KEY,
    tenant_id VARCHAR(64) NOT NULL,
    subject_type VARCHAR(32) NOT NULL,
    subject_id VARCHAR(128) NOT NULL,
    resource_type VARCHAR(128) NOT NULL,
    resource_id VARCHAR(128) NOT NULL,
    action VARCHAR(128) NOT NULL,
    UNIQUE (tenant_id, subject_type, subject_id, resource_type, resource_id, action)
);

CREATE TABLE IF NOT EXISTS authz_audit_log (
    id BIGSERIAL PRIMARY KEY,
    decision_id VARCHAR(64) NOT NULL,
    request_id VARCHAR(64) NOT NULL DEFAULT '',
    tenant_id VARCHAR(64) NOT NULL,
    subject_id VARCHAR(128) NOT NULL,
    resource_type VARCHAR(128) NOT NULL,
    resource_id VARCHAR(128) NOT NULL,
    action VARCHAR(128) NOT NULL,
    allow_flag BOOLEAN NOT NULL,
    reason VARCHAR(512) NOT NULL DEFAULT '',
    policy_version VARCHAR(64) NOT NULL DEFAULT '',
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_authz_permission ON authz_permissions (tenant_id, resource_type, action);
CREATE INDEX IF NOT EXISTS idx_authz_grant_resource ON authz_resource_grants (tenant_id, resource_type, resource_id, action);
CREATE INDEX IF NOT EXISTS idx_authz_audit_tenant ON authz_audit_log (tenant_id, created_at);
