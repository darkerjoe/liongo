CREATE TABLE IF NOT EXISTS authz_roles (
    id BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
    tenant_id VARCHAR(64) NOT NULL,
    code VARCHAR(128) NOT NULL,
    name VARCHAR(255) NOT NULL DEFAULT '',
    PRIMARY KEY (id),
    UNIQUE KEY uk_authz_role (tenant_id, code)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

CREATE TABLE IF NOT EXISTS authz_permissions (
    id BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
    tenant_id VARCHAR(64) NOT NULL,
    resource_type VARCHAR(128) NOT NULL,
    action VARCHAR(128) NOT NULL,
    effect VARCHAR(8) NOT NULL DEFAULT 'allow',
    condition_json TEXT NULL,
    fields_json TEXT NULL,
    version BIGINT NOT NULL DEFAULT 1,
    PRIMARY KEY (id),
    KEY idx_authz_permission (tenant_id, resource_type, action)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

CREATE TABLE IF NOT EXISTS authz_role_permissions (
    role_id BIGINT UNSIGNED NOT NULL,
    permission_id BIGINT UNSIGNED NOT NULL,
    PRIMARY KEY (role_id, permission_id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

CREATE TABLE IF NOT EXISTS authz_subject_roles (
    tenant_id VARCHAR(64) NOT NULL,
    subject_type VARCHAR(32) NOT NULL,
    subject_id VARCHAR(128) NOT NULL,
    role_id BIGINT UNSIGNED NOT NULL,
    PRIMARY KEY (tenant_id, subject_type, subject_id, role_id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

CREATE TABLE IF NOT EXISTS authz_role_inheritance (
    parent_role_id BIGINT UNSIGNED NOT NULL,
    child_role_id BIGINT UNSIGNED NOT NULL,
    PRIMARY KEY (parent_role_id, child_role_id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

CREATE TABLE IF NOT EXISTS authz_resource_grants (
    id BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
    tenant_id VARCHAR(64) NOT NULL,
    subject_type VARCHAR(32) NOT NULL,
    subject_id VARCHAR(128) NOT NULL,
    resource_type VARCHAR(128) NOT NULL,
    resource_id VARCHAR(128) NOT NULL,
    action VARCHAR(128) NOT NULL,
    PRIMARY KEY (id),
    UNIQUE KEY uk_authz_grant (tenant_id, subject_type, subject_id, resource_type, resource_id, action),
    KEY idx_authz_grant_resource (tenant_id, resource_type, resource_id, action)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

CREATE TABLE IF NOT EXISTS authz_audit_log (
    id BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
    decision_id VARCHAR(64) NOT NULL,
    request_id VARCHAR(64) NOT NULL DEFAULT '',
    tenant_id VARCHAR(64) NOT NULL,
    subject_id VARCHAR(128) NOT NULL,
    resource_type VARCHAR(128) NOT NULL,
    resource_id VARCHAR(128) NOT NULL,
    action VARCHAR(128) NOT NULL,
    allow_flag TINYINT(1) NOT NULL,
    reason VARCHAR(512) NOT NULL DEFAULT '',
    policy_version VARCHAR(64) NOT NULL DEFAULT '',
    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    PRIMARY KEY (id),
    KEY idx_authz_audit_tenant (tenant_id, created_at)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;
