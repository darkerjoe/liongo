// +----------------------------------------------------------------------
// | darkerjoe [ TheNightGaveMeBlackEyes,ButIUseThemToSearchForLight ]
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Author: darkerjoe <xujoehall@gmail.com> | <gzxuchao@163.com>
// +----------------------------------------------------------------------
// | Description: 单元测试：authorizer_test.go
// +----------------------------------------------------------------------

package mysql

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/darkerjoe/liongo/v8/core"
)

func TestConditionMatches(t *testing.T) {
	req := core.AuthzRequest{
		Subject: core.Subject{ID: "u1", TenantID: "t1", Attributes: map[string]any{"department_id": "d1"}},
		Resource: core.Resource{Type: "article", ID: "1", TenantID: "t1", Attributes: map[string]any{
			"owner_id": "u1", "status": "published", "department_id": "d1",
		}},
		Action: "read",
	}
	cases := []string{
		``,
		`{"owner":true}`,
		`{"tenant":true}`,
		`{"status":["published","draft"]}`,
		`{"department":"d1"}`,
	}
	for _, condition := range cases {
		ok, err := conditionMatches(condition, req)
		if err != nil || !ok {
			t.Errorf("condition %s: ok=%v err=%v", condition, ok, err)
		}
	}
	if ok, _ := conditionMatches(`{"owner":true}`, core.AuthzRequest{
		Subject: core.Subject{ID: "u2"}, Resource: core.Resource{Attributes: map[string]any{"owner_id": "u1"}},
	}); ok {
		t.Error("owner condition should fail")
	}
	if _, err := conditionMatches(`{"unknown":true}`, req); err == nil {
		t.Error("unknown condition should fail closed")
	}
}

func TestTimeWindowCondition(t *testing.T) {
	req := core.AuthzRequest{}
	now := time.Now()
	condition := `{"time_window":{"start":"` + now.Add(-time.Hour).Format(time.RFC3339) + `","end":"` + now.Add(time.Hour).Format(time.RFC3339) + `"}}`
	if ok, err := conditionMatches(condition, req); err != nil || !ok {
		t.Fatalf("ok=%v err=%v", ok, err)
	}
}

func TestNewRequiresDB(t *testing.T) {
	if _, err := New(nil); err == nil {
		t.Fatal("expected database error")
	}
}

func TestBatchAuthorizeStopsOnError(t *testing.T) {
	authorizer := &Authorizer{}
	if _, err := authorizer.BatchAuthorize(context.Background(), []core.AuthzRequest{{}}); !errors.Is(err, core.ErrTenantRequired) {
		t.Fatalf("err=%v", err)
	}
}

func TestValidPrefix(t *testing.T) {
	if !validPrefix("authz_") || validPrefix("authz-") || validPrefix("") {
		t.Fatal("prefix validation failed")
	}
}
