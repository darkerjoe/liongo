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

package cli

import (
	"context"
	"errors"
	"os"
	"testing"

	"github.com/darkerjoe/liongo/v8/core"
)

func TestNewRequiresRunner(t *testing.T) {
	if _, err := New(map[string]any{}); err == nil {
		t.Fatal("missing runner should fail")
	}
}

func TestLegacyRun(t *testing.T) {
	called := false
	entry, err := New(map[string]any{
		"legacy": func(context.Context) error {
			called = true
			return nil
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	if err := entry.Run(context.Background(), nil); err != nil {
		t.Fatal(err)
	}
	if !called {
		t.Fatal("legacy was not called")
	}
}

func TestRegistryCommand(t *testing.T) {
	registry := NewRegistry()
	called := false
	if err := registry.Register("hello", func(_ context.Context, invocation core.Invocation) (core.Reply, error) {
		called = true
		if invocation.StringAttr("cli.command") != "hello" {
			t.Fatalf("attrs=%+v", invocation.Attributes)
		}
		return core.Reply{Code: "ok"}, nil
	}); err != nil {
		t.Fatal(err)
	}
	entry, err := New(map[string]any{"commands": registry})
	if err != nil {
		t.Fatal(err)
	}
	oldArgs := os.Args
	defer func() { os.Args = oldArgs }()
	os.Args = []string{"app", "hello", "--name=lion"}
	if err := entry.Run(context.Background(), dispatcherFunc(func(_ context.Context, invocation core.Invocation) (core.Reply, error) {
		handler, _ := registry.Lookup(invocation.Action[4:])
		return handler(context.Background(), invocation)
	})); err != nil {
		t.Fatal(err)
	}
	if !called {
		t.Fatal("command was not called")
	}
}

func TestCommandExitCode(t *testing.T) {
	registry := NewRegistry()
	if err := registry.Register("fail", func(context.Context, core.Invocation) (core.Reply, error) {
		return core.Reply{Code: "failed", Attributes: map[string]any{"cli.exit_code": 2}}, nil
	}); err != nil {
		t.Fatal(err)
	}
	entry, err := New(map[string]any{"commands": registry})
	if err != nil {
		t.Fatal(err)
	}
	oldArgs := os.Args
	defer func() { os.Args = oldArgs }()
	os.Args = []string{"app", "fail"}
	err = entry.Run(context.Background(), dispatcherFunc(func(_ context.Context, invocation core.Invocation) (core.Reply, error) {
		handler, _ := registry.Lookup(invocation.StringAttr("cli.command"))
		return handler(context.Background(), invocation)
	}))
	var exit *core.ExitError
	if !errors.As(err, &exit) || exit.Code != 2 {
		t.Fatalf("err=%v", err)
	}
}

func TestLegacyError(t *testing.T) {
	want := errors.New("boom")
	entry, err := New(map[string]any{
		"legacy": func(context.Context) error { return want },
	})
	if err != nil {
		t.Fatal(err)
	}
	if !errors.Is(entry.Run(context.Background(), nil), want) {
		t.Fatal("error was not propagated")
	}
}

type dispatcherFunc func(context.Context, core.Invocation) (core.Reply, error)

func (f dispatcherFunc) Dispatch(ctx context.Context, invocation core.Invocation) (core.Reply, error) {
	return f(ctx, invocation)
}
