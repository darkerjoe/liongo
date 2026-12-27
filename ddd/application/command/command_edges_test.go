// +----------------------------------------------------------------------
// | darkerjoe [ TheNightGaveMeBlackEyes,ButIUseThemToSearchForLight ]
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Author: darkerjoe <xujoehall@gmail.com> | <gzxuchao@163.com>
// +----------------------------------------------------------------------
// | Description: Command registry, idempotency and transaction edge tests
// +----------------------------------------------------------------------
package command

import (
	"context"
	"testing"
	"time"
)

type edgeCommand struct {
	name string
	id   string
}

func (c edgeCommand) CommandName() string { return c.name }
func (c edgeCommand) CommandID() string   { return c.id }

func TestCommandDispatcherEdges(t *testing.T) {
	handler := HandlerFunc(func(context.Context, Command) error { return nil })
	var nilDispatcher *Dispatcher
	if err := nilDispatcher.Register("x", handler); err == nil {
		t.Fatal("nil dispatcher register should fail")
	}
	if err := nilDispatcher.Dispatch(context.Background(), edgeCommand{name: "x"}); err == nil {
		t.Fatal("nil dispatcher dispatch should fail")
	}
	dispatcher := NewDispatcher()
	if err := dispatcher.Register("", handler); err == nil {
		t.Fatal("empty command name should fail")
	}
	if err := dispatcher.Register("x", nil); err == nil {
		t.Fatal("nil command handler should fail")
	}
	if err := dispatcher.Register("x", handler); err != nil {
		t.Fatal(err)
	}
	if err := dispatcher.Register("x", handler); err == nil {
		t.Fatal("duplicate command handler should fail")
	}
	if err := dispatcher.Dispatch(context.Background(), nil); err == nil {
		t.Fatal("nil command should fail")
	}
	if err := dispatcher.Dispatch(context.Background(), edgeCommand{name: ""}); err == nil {
		t.Fatal("empty command name dispatch should fail")
	}
	if err := dispatcher.Dispatch(context.Background(), edgeCommand{name: "missing"}); err == nil {
		t.Fatal("unknown command should fail")
	}
	typed := CommandHandler[edgeCommand](func(context.Context, edgeCommand) error { return nil })
	if err := typed.Handle(context.Background(), otherCommand{}); err == nil {
		t.Fatal("typed command handler type mismatch should fail")
	}
}

func TestCommandIdempotencyAndTransactionEdges(t *testing.T) {
	store := NewMemoryIdempotency()
	canceled, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := store.Acquire(canceled, "k", time.Second); err == nil {
		t.Fatal("cancelled acquire should fail")
	}
	if err := store.Complete(canceled, "k"); err == nil {
		t.Fatal("cancelled complete should fail")
	}
	if err := store.Release(canceled, "k"); err == nil {
		t.Fatal("cancelled release should fail")
	}
	if acquired, err := store.Acquire(context.Background(), "", time.Second); err == nil || acquired {
		t.Fatalf("empty key acquire=(%v,%v)", acquired, err)
	}
	if acquired, err := store.Acquire(context.Background(), "k", 0); err == nil || acquired {
		t.Fatalf("zero ttl acquire=(%v,%v)", acquired, err)
	}
	if acquired, err := store.Acquire(context.Background(), "k", time.Second); err != nil || !acquired {
		t.Fatalf("first acquire=(%v,%v)", acquired, err)
	}
	if acquired, err := store.Acquire(context.Background(), "k", time.Second); err != nil || acquired {
		t.Fatalf("second acquire=(%v,%v)", acquired, err)
	}
	if err := store.Release(context.Background(), "k"); err != nil {
		t.Fatal(err)
	}
	if acquired, err := store.Acquire(context.Background(), "k", time.Second); err != nil || !acquired {
		t.Fatalf("reacquire=(%v,%v)", acquired, err)
	}

	handler := HandlerFunc(func(context.Context, Command) error { return nil })
	if err := IdempotencyMiddleware(nil, time.Second)(handler).Handle(context.Background(), edgeCommand{name: "x", id: "1"}); err == nil {
		t.Fatal("nil idempotency store should fail")
	}
	if err := IdempotencyMiddleware(store, time.Second)(handler).Handle(context.Background(), otherCommand{}); err == nil {
		t.Fatal("command without id should fail")
	}
	if err := IdempotencyMiddleware(store, time.Second)(handler).Handle(context.Background(), edgeCommand{name: "x"}); err == nil {
		t.Fatal("empty command id should fail")
	}

	ctx := WithTx(nil, nil)
	if tx, ok := TxFromContext(ctx); ok || tx != nil {
		t.Fatalf("nil tx from context=(%v,%v)", tx, ok)
	}
	if _, ok := TxFromContext(nil); ok {
		t.Fatal("nil context should not contain tx")
	}
	if err := TransactionMiddleware(nil)(handler).Handle(context.Background(), edgeCommand{name: "x"}); err == nil {
		t.Fatal("nil transaction db should fail")
	}
}
