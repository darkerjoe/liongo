CREATE TABLE IF NOT EXISTS authz_roles (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    tenant_id TEXT NOT NULL,
    code TEXT NOT NULL,
    name TEXT NOT NULL DEFAULT '',
    UNIQUE (tenant_id, code)
);

CREATE TABLE IF NOT EXISTS authz_permissions (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    tenant_id TEXT NOT NULL,
    resource_type TEXT NOT NULL,
    action TEXT NOT NULL,
    effect TEXT NOT NULL DEFAULT 'allow',
    condition_json TEXT NULL,
    fields_json TEXT NULL,
    version INTEGER NOT NULL DEFAULT 1
);

CREATE TABLE IF NOT EXISTS authz_role_permissions (
    role_id INTEGER NOT NULL,
    permission_id INTEGER NOT NULL,
    PRIMARY KEY (role_id, permission_id)
);

CREATE TABLE IF NOT EXISTS authz_subject_roles (
    tenant_id TEXT NOT NULL,
    subject_type TEXT NOT NULL,
    subject_id TEXT NOT NULL,
    role_id INTEGER NOT NULL,
    PRIMARY KEY (tenant_id, subject_type, subject_id, role_id)
);

CREATE TABLE IF NOT EXISTS authz_role_inheritance (
    parent_role_id INTEGER NOT NULL,
    child_role_id INTEGER NOT NULL,
    PRIMARY KEY (parent_role_id, child_role_id)
);

CREATE TABLE IF NOT EXISTS authz_resource_grants (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    tenant_id TEXT NOT NULL,
    subject_type TEXT NOT NULL,
    subject_id TEXT NOT NULL,
    resource_type TEXT NOT NULL,
    resource_id TEXT NOT NULL,
    action TEXT NOT NULL,
    UNIQUE (tenant_id, subject_type, subject_id, resource_type, resource_id, action)
);

CREATE TABLE IF NOT EXISTS authz_audit_log (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    decision_id TEXT NOT NULL,
    request_id TEXT NOT NULL DEFAULT '',
    tenant_id TEXT NOT NULL,
    subject_id TEXT NOT NULL,
    resource_type TEXT NOT NULL,
    resource_id TEXT NOT NULL,
    action TEXT NOT NULL,
    allow_flag INTEGER NOT NULL,
    reason TEXT NOT NULL DEFAULT '',
    policy_version TEXT NOT NULL DEFAULT '',
    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX IF NOT EXISTS idx_authz_permission ON authz_permissions (tenant_id, resource_type, action);
CREATE INDEX IF NOT EXISTS idx_authz_grant_resource ON authz_resource_grants (tenant_id, resource_type, resource_id, action);
CREATE INDEX IF NOT EXISTS idx_authz_audit_tenant ON authz_audit_log (tenant_id, created_at);
