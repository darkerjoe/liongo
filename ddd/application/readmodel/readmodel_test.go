// +----------------------------------------------------------------------
// | darkerjoe [ TheNightGaveMeBlackEyes,ButIUseThemToSearchForLight ]
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Author: darkerjoe <xujoehall@gmail.com> | <gzxuchao@163.com>
// +----------------------------------------------------------------------
// | Description: Read-model registry tests
// +----------------------------------------------------------------------
package readmodel

import (
	"context"
	"testing"

	"github.com/darkerjoe/liongo/core"
	"github.com/darkerjoe/liongo/ddd/domain/event"
)

type testProjection struct{}

func (testProjection) Name() string { return "test view" }

func (testProjection) Apply(context.Context, core.Db, event.Record) error { return nil }

func TestRegistry(t *testing.T) {
	registry := NewRegistry()
	if err := registry.Register(Registration{Projection: testProjection{}, Consistency: Asynchronous}); err != nil {
		t.Fatal(err)
	}
	if err := registry.Register(Registration{Projection: testProjection{}, Consistency: Asynchronous}); err == nil {
		t.Fatal("duplicate registration should fail")
	}
	if err := registry.Register(Registration{Projection: testProjection{}, Consistency: "bad"}); err == nil {
		t.Fatal("invalid consistency should fail")
	}
	item, ok := registry.Get("test view")
	if !ok || item.Consistency != Asynchronous {
		t.Fatalf("item=%+v ok=%v", item, ok)
	}
	if got := len(registry.All()); got != 1 {
		t.Fatalf("all=%d", got)
	}
}
