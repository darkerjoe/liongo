// +----------------------------------------------------------------------
// | darkerjoe [ TheNightGaveMeBlackEyes,ButIUseThemToSearchForLight ]
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Author: darkerjoe <xujoehall@gmail.com> | <gzxuchao@163.com>
// +----------------------------------------------------------------------
// | Description: 单元测试：field_test.go
// +----------------------------------------------------------------------

package field

import (
	"context"
	"testing"

	"github.com/darkerjoe/liongo/v8/core"
)

func TestFieldFiltering(t *testing.T) {
	ctx := core.WithDecision(context.Background(), core.Decision{
		Allow:  true,
		Fields: core.FieldSet{Read: []string{"title"}, Write: []string{"title"}},
	})
	fields, err := FromContext(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if !ReadAllowed(fields, "title") || ReadAllowed(fields, "secret") {
		t.Fatal("read allowlist failed")
	}
	if !WriteAllowed(fields, "title") || WriteAllowed(fields, "secret") {
		t.Fatal("write allowlist failed")
	}
	filtered := FilterMap(fields, map[string]any{"title": "hello", "secret": "no"})
	if len(filtered) != 1 || filtered["title"] != "hello" {
		t.Fatalf("filtered = %+v", filtered)
	}
	if err := RequireWrite(fields, []string{"title"}); err != nil {
		t.Fatal(err)
	}
	if err := RequireWrite(fields, []string{"secret"}); err == nil {
		t.Fatal("expected write rejection")
	}
}

func TestWildcardFields(t *testing.T) {
	fields := core.FieldSet{Read: []string{"*"}, Write: []string{"*"}}
	if !ReadAllowed(fields, "anything") || !WriteAllowed(fields, "anything") {
		t.Fatal("wildcard should allow all")
	}
}

func TestEmptyFieldsDenyAll(t *testing.T) {
	ctx := core.WithDecision(context.Background(), core.Decision{Allow: true})
	fields, _ := FromContext(ctx)
	if ReadAllowed(fields, "title") || WriteAllowed(fields, "title") {
		t.Fatal("empty field set should deny all")
	}
}
