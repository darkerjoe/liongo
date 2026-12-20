// +----------------------------------------------------------------------
// | darkerjoe [ TheNightGaveMeBlackEyes,ButIUseThemToSearchForLight ]
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Author: darkerjoe <xujoehall@gmail.com> | <gzxuchao@163.com>
// +----------------------------------------------------------------------
// | Description: 单元测试：bench_test.go
// +----------------------------------------------------------------------

package acceptance

import (
	"testing"

	"github.com/darkerjoe/liongo/v8/core"
	authzfield "github.com/darkerjoe/liongo/v8/internal/authz/field"
	authzscope "github.com/darkerjoe/liongo/v8/internal/authz/scope"
	authztenant "github.com/darkerjoe/liongo/v8/internal/authz/tenant"
)

func BenchmarkResolveTenant(b *testing.B) {
	resolver := authztenant.Resolver{}
	input := authztenant.Input{Principal: core.Principal{
		SubjectID: "u1", HomeTenantID: "t1", TenantIDs: []string{"t1", "t2"},
	}}
	for i := 0; i < b.N; i++ {
		if _, err := resolver.Resolve(input); err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkApplyWhere(b *testing.B) {
	scope := core.AccessScope{TenantID: "t1", RowFilter: map[string]any{"owner_id": "u1"}}
	for i := 0; i < b.N; i++ {
		if _, err := authzscope.ApplyWhere(scope, map[string]any{"status": "published"}); err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkFilterFields(b *testing.B) {
	fields := core.FieldSet{Read: []string{"title", "status"}}
	values := map[string]any{"title": "hello", "status": "draft", "secret": "no"}
	for i := 0; i < b.N; i++ {
		_ = authzfield.FilterMap(fields, values)
	}
}
