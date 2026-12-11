// +----------------------------------------------------------------------
// | darkerjoe [ TheNightGaveMeBlackEyes,ButIUseThemToSearchForLight ]
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Author: darkerjoe <xujoehall@gmail.com> | <gzxuchao@163.com>
// +----------------------------------------------------------------------
// | Description: 单元测试：entry_test.go
// +----------------------------------------------------------------------

package core

import (
	"context"
	"testing"
)

type testEntry struct{ name string }

func (e testEntry) Name() string                          { return e.name }
func (e testEntry) Run(context.Context, Dispatcher) error { return nil }

func TestEntryRegistry(t *testing.T) {
	RegisterEntry("test-entry", func(config map[string]any) (Entry, error) {
		return testEntry{name: "test-entry"}, nil
	})
	entry, err := NewEntry("test-entry", nil)
	if err != nil {
		t.Fatal(err)
	}
	if entry.Name() != "test-entry" {
		t.Fatalf("name=%q", entry.Name())
	}
	if _, err := NewEntry("missing-entry", nil); err == nil {
		t.Fatal("missing entry should fail")
	}
}

func TestInvocationAttributes(t *testing.T) {
	invocation := Invocation{Attributes: map[string]any{
		"mq.attempt": 3,
		"mq.topic":   "tasks",
	}}
	if got := invocation.IntAttr("mq.attempt"); got != 3 {
		t.Fatalf("attempt=%d", got)
	}
	if got := invocation.StringAttr("mq.topic"); got != "tasks" {
		t.Fatalf("topic=%q", got)
	}
	reply := Reply{Attributes: map[string]any{"mq.ack": true}}
	if value, ok := reply.Attr("mq.ack"); !ok || value != true {
		t.Fatalf("ack=%v ok=%v", value, ok)
	}
}
