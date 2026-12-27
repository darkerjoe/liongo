// +----------------------------------------------------------------------
// | darkerjoe [ TheNightGaveMeBlackEyes,ButIUseThemToSearchForLight ]
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Author: darkerjoe <xujoehall@gmail.com> | <gzxuchao@163.com>
// +----------------------------------------------------------------------
// | Description: Read model registry validation and lookup edge tests
// +----------------------------------------------------------------------
package readmodel

import (
	"context"
	"testing"

	"github.com/darkerjoe/liongo/core"
	"github.com/darkerjoe/liongo/ddd/domain/event"
)

type readmodelTestProjection struct{ name string }

func (p readmodelTestProjection) Name() string { return p.name }
func (readmodelTestProjection) Apply(context.Context, core.Db, event.Record) error {
	return nil
}

func TestReadModelRegistryEdges(t *testing.T) {
	var nilRegistry *Registry
	if err := nilRegistry.Register(Registration{}); err == nil {
		t.Fatal("nil registry register should fail")
	}
	if _, ok := nilRegistry.Get("x"); ok {
		t.Fatal("nil registry get should fail")
	}
	if nilRegistry.All() != nil {
		t.Fatal("nil registry all should be nil")
	}
	registry := NewRegistry()
	if err := registry.Register(Registration{}); err == nil {
		t.Fatal("nil projection should fail")
	}
	if err := registry.Register(Registration{Projection: readmodelTestProjection{}}); err == nil {
		t.Fatal("empty projection name should fail")
	}
	if err := registry.Register(Registration{
		Projection: readmodelTestProjection{name: "view"}, Consistency: Consistency("invalid"),
	}); err == nil {
		t.Fatal("invalid consistency should fail")
	}
	if err := registry.Register(Registration{
		Projection: readmodelTestProjection{name: "view"}, Consistency: Asynchronous,
	}); err != nil {
		t.Fatal(err)
	}
	if item, ok := registry.Get("view"); !ok || item.Projection.Name() != "view" {
		t.Fatalf("Get=(%+v,%v)", item, ok)
	}
	if all := registry.All(); len(all) != 1 {
		t.Fatalf("All=%+v", all)
	}
	if err := registry.Register(Registration{
		Projection: readmodelTestProjection{name: "view"}, Consistency: Asynchronous,
	}); err == nil {
		t.Fatal("duplicate read model should fail")
	}
}
