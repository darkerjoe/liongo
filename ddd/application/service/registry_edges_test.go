// +----------------------------------------------------------------------
// | darkerjoe [ TheNightGaveMeBlackEyes,ButIUseThemToSearchForLight ]
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Author: darkerjoe <xujoehall@gmail.com> | <gzxuchao@163.com>
// +----------------------------------------------------------------------
// | Description: Service registry panic and resolution edge tests
// +----------------------------------------------------------------------
package service

import (
	"context"
	"testing"
)

func TestServiceMustRegisterEdges(t *testing.T) {
	registry := NewRegistry()
	factory := func() Service {
		return serviceFunc(func(context.Context, Input) (any, error) { return nil, nil })
	}
	registry.MustRegister("context", "usecase", factory)
	assertServicePanics(t, func() { registry.MustRegister("context", "usecase", factory) })
	assertServicePanics(t, func() { registry.MustRegister("empty", "", factory) })
	assertServicePanics(t, func() { registry.MustRegister("", "usecase", factory) })
	assertServicePanics(t, func() { registry.MustRegister("nilfactory", "usecase", nil) })
	if _, ok := registry.Resolve("", "usecase"); ok {
		t.Fatal("empty context should not resolve")
	}
	if _, ok := registry.Resolve("context", ""); ok {
		t.Fatal("empty usecase should not resolve")
	}
	if _, ok := registry.Resolve("missing", "missing"); ok {
		t.Fatal("missing service should not resolve")
	}
}

type serviceFunc func(context.Context, Input) (any, error)

func (f serviceFunc) Execute(ctx context.Context, in Input) (any, error) { return f(ctx, in) }

func assertServicePanics(t *testing.T, fn func()) {
	t.Helper()
	defer func() {
		if recover() == nil {
			t.Fatal("expected panic")
		}
	}()
	fn()
}
