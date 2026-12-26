// +----------------------------------------------------------------------
// | darkerjoe [ TheNightGaveMeBlackEyes,ButIUseThemToSearchForLight ]
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Author: darkerjoe <xujoehall@gmail.com> | <gzxuchao@163.com>
// +----------------------------------------------------------------------
// | Description: Command dispatcher tests
// +----------------------------------------------------------------------
package command

import (
	"context"
	"errors"
	"testing"
)

type testCommand struct{ value string }

func (c testCommand) CommandName() string { return "test.command" }

func TestDispatcherDispatchAndMiddleware(t *testing.T) {
	var order []string
	dispatcher := NewDispatcher(func(next Handler) Handler {
		return HandlerFunc(func(ctx context.Context, cmd Command) error {
			order = append(order, "outer-before")
			err := next.Handle(ctx, cmd)
			order = append(order, "outer-after")
			return err
		})
	}, func(next Handler) Handler {
		return HandlerFunc(func(ctx context.Context, cmd Command) error {
			order = append(order, "inner-before")
			err := next.Handle(ctx, cmd)
			order = append(order, "inner-after")
			return err
		})
	})
	if err := dispatcher.Register("test.command", HandlerFunc(func(_ context.Context, cmd Command) error {
		order = append(order, "handler:"+cmd.(testCommand).value)
		return nil
	})); err != nil {
		t.Fatal(err)
	}
	if err := dispatcher.Dispatch(context.Background(), testCommand{value: "x"}); err != nil {
		t.Fatal(err)
	}
	want := []string{"outer-before", "inner-before", "handler:x", "inner-after", "outer-after"}
	if len(order) != len(want) {
		t.Fatalf("order=%v", order)
	}
	for i := range want {
		if order[i] != want[i] {
			t.Fatalf("order=%v want=%v", order, want)
		}
	}
}

func TestDispatcherErrors(t *testing.T) {
	dispatcher := NewDispatcher()
	if err := dispatcher.Register("test.command", nil); !errors.Is(err, ErrInvalidCommand) {
		t.Fatalf("nil handler err=%v", err)
	}
	if err := dispatcher.Register("test.command", HandlerFunc(func(context.Context, Command) error { return nil })); err != nil {
		t.Fatal(err)
	}
	if err := dispatcher.Register("test.command", HandlerFunc(func(context.Context, Command) error { return nil })); !errors.Is(err, ErrDuplicateHandler) {
		t.Fatalf("duplicate err=%v", err)
	}
	if err := dispatcher.Dispatch(context.Background(), nil); !errors.Is(err, ErrInvalidCommand) {
		t.Fatalf("nil command err=%v", err)
	}
	if err := dispatcher.Dispatch(context.Background(), otherCommand{}); !errors.Is(err, ErrUnknownCommand) {
		t.Fatalf("unknown err=%v", err)
	}
}

func TestTypedCommandHelpers(t *testing.T) {
	dispatcher := NewDispatcher()
	var got string
	if err := RegisterTyped(dispatcher, "test.command", func(_ context.Context, cmd testCommand) error {
		got = cmd.value
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	if err := DispatchTyped(context.Background(), dispatcher, testCommand{value: "typed"}); err != nil {
		t.Fatal(err)
	}
	if got != "typed" {
		t.Fatalf("got=%q", got)
	}
	if err := RegisterTyped(dispatcher, "test.command", func(context.Context, testCommand) error { return nil }); !errors.Is(err, ErrDuplicateHandler) {
		t.Fatalf("duplicate err=%v", err)
	}
}

type otherCommand struct{}

func (otherCommand) CommandName() string { return "other.command" }
