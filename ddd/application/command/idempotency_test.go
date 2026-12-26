// +----------------------------------------------------------------------
// | darkerjoe [ TheNightGaveMeBlackEyes,ButIUseThemToSearchForLight ]
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Author: darkerjoe <xujoehall@gmail.com> | <gzxuchao@163.com>
// +----------------------------------------------------------------------
// | Description: Command idempotency middleware tests
// +----------------------------------------------------------------------
package command

import (
	"context"
	"errors"
	"testing"
	"time"
)

type identifiedCommand struct {
	id   string
	fail bool
}

func (c identifiedCommand) CommandName() string { return "test.identified" }
func (c identifiedCommand) CommandID() string   { return c.id }

func TestIdempotencyMiddleware(t *testing.T) {
	store := NewMemoryIdempotency()
	dispatcher := NewDispatcher(IdempotencyMiddleware(store, time.Minute))
	calls := 0
	if err := dispatcher.Register("test.identified", HandlerFunc(func(_ context.Context, raw Command) error {
		calls++
		if raw.(identifiedCommand).fail {
			return errors.New("failed")
		}
		return nil
	})); err != nil {
		t.Fatal(err)
	}
	if err := dispatcher.Dispatch(context.Background(), identifiedCommand{id: "cmd-1"}); err != nil {
		t.Fatal(err)
	}
	if err := dispatcher.Dispatch(context.Background(), identifiedCommand{id: "cmd-1"}); !errors.Is(err, ErrDuplicateCommand) {
		t.Fatalf("duplicate err=%v", err)
	}
	if calls != 1 {
		t.Fatalf("calls=%d, want 1", calls)
	}
	if err := dispatcher.Dispatch(context.Background(), identifiedCommand{id: "cmd-2", fail: true}); err == nil {
		t.Fatal("failed command should return error")
	}
	if err := dispatcher.Dispatch(context.Background(), identifiedCommand{id: "cmd-2"}); err != nil {
		t.Fatalf("released key should be retryable: %v", err)
	}
	if calls != 3 {
		t.Fatalf("calls=%d, want 3", calls)
	}
}

func TestIdempotencyRequiresID(t *testing.T) {
	dispatcher := NewDispatcher(IdempotencyMiddleware(NewMemoryIdempotency(), time.Minute))
	if err := dispatcher.Register("test.command", HandlerFunc(func(context.Context, Command) error { return nil })); err != nil {
		t.Fatal(err)
	}
	if err := dispatcher.Dispatch(context.Background(), testCommand{}); !errors.Is(err, ErrIdempotencyKeyMissing) {
		t.Fatalf("err=%v", err)
	}
}
