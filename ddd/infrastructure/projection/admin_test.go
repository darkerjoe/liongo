// +----------------------------------------------------------------------
// | darkerjoe [ TheNightGaveMeBlackEyes,ButIUseThemToSearchForLight ]
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Author: darkerjoe <xujoehall@gmail.com> | <gzxuchao@163.com>
// +----------------------------------------------------------------------
// | Description: Generic projection admin authorization and audit tests
// +----------------------------------------------------------------------
package projection

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestWorkerAdminAuthorizerAndAudit(t *testing.T) {
	identity := AdminIdentity{SubjectID: "user-1", SubjectType: "user", TenantID: "tenant-1", Scopes: []string{"iam.admin"}}
	var audited MaintenanceEvent
	worker := &Worker{
		adminAuthorizer: AdminAuthorizerFunc(func(context.Context, *http.Request) (AdminIdentity, error) {
			return identity, nil
		}),
		maintenanceAuditor: MaintenanceAuditorFunc(func(_ context.Context, event MaintenanceEvent) error {
			audited = event
			return nil
		}),
	}
	request := httptest.NewRequest(http.MethodPost, "/rebuild", nil)
	got, err := worker.authorizeAdmin(request)
	if err != nil {
		t.Fatal(err)
	}
	if got.SubjectID != identity.SubjectID || got.TenantID != identity.TenantID {
		t.Fatalf("identity=%+v", got)
	}
	opErr := errors.New("boom")
	if err := worker.auditMaintenance(context.Background(), maintenanceRequest{
		kind: "rebuild", name: "task-view", identity: identity, requestID: "req-1",
	}, opErr); err != nil {
		t.Fatal(err)
	}
	if audited.Action != "rebuild" || audited.Projection != "task-view" || audited.Success || audited.Error != "boom" || audited.RequestID != "req-1" {
		t.Fatalf("audit event=%+v", audited)
	}
	if audited.Identity.SubjectID != "user-1" || audited.Identity.TenantID != "tenant-1" {
		t.Fatalf("audit identity=%+v", audited.Identity)
	}
}

func TestWorkerAdminAuthorizerErrors(t *testing.T) {
	for _, want := range []error{ErrAdminUnauthorized, ErrAdminForbidden} {
		worker := &Worker{adminAuthorizer: AdminAuthorizerFunc(func(context.Context, *http.Request) (AdminIdentity, error) {
			return AdminIdentity{}, want
		})}
		_, err := worker.authorizeAdmin(httptest.NewRequest(http.MethodPost, "/replay", nil))
		if !errors.Is(err, want) {
			t.Fatalf("err=%v want=%v", err, want)
		}
	}
}
