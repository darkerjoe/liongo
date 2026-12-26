// +----------------------------------------------------------------------
// | darkerjoe [ TheNightGaveMeBlackEyes,ButIUseThemToSearchForLight ]
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Author: darkerjoe <xujoehall@gmail.com> | <gzxuchao@163.com>
// +----------------------------------------------------------------------
// | Description: Projection compatibility aliases for generic admin contracts
// +----------------------------------------------------------------------
package projection

import (
	"github.com/darkerjoe/liongo/ops/admin"
)

// Compatibility aliases for the generic admin contracts. New code should use
// ops/admin directly.
type AdminIdentity = admin.Identity

type AdminAuthorizer = admin.Authorizer

type AdminAuthorizerFunc = admin.AuthorizerFunc

type MaintenanceEvent = admin.AuditEvent

type MaintenanceAuditor = admin.Auditor

type MaintenanceAuditorFunc = admin.AuditorFunc

var (
	ErrAdminUnauthorized = admin.ErrUnauthorized
	ErrAdminForbidden    = admin.ErrForbidden
)
