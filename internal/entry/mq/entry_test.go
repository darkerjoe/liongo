package mq

import (
	"context"
	"testing"

	"github.com/darkerjoe/liongo/core"
)

type fakeConsumer struct {
	message Message
}

func (f fakeConsumer) Consume(ctx context.Context, handler Handler) error {
	_, _, err := handler(ctx, f.message)
	return err
}

func TestNewRequiresConsumer(t *testing.T) {
	if _, err := New(map[string]any{}); err == nil {
		t.Fatal("missing consumer should fail")
	}
}

func TestRunDispatches(t *testing.T) {
	entry, err := New(map[string]any{"consumer": fakeConsumer{message: Message{
		ID: "m1", Topic: "tasks", Action: "task.created", Payload: "p",
	}}})
	if err != nil {
		t.Fatal(err)
	}
	called := false
	err = entry.Run(context.Background(), dispatcherFunc(func(_ context.Context, invocation core.Invocation) (core.Reply, error) {
		called = true
		if invocation.StringAttr("mq.message_id") != "m1" || invocation.Action != "task.created" {
			t.Fatalf("invocation=%+v", invocation)
		}
		return core.Reply{Code: "ok"}, nil
	}))
	if err != nil {
		t.Fatal(err)
	}
	if !called {
		t.Fatal("dispatcher was not called")
	}
}

type dispatcherFunc func(context.Context, core.Invocation) (core.Reply, error)

func (f dispatcherFunc) Dispatch(ctx context.Context, invocation core.Invocation) (core.Reply, error) {
	return f(ctx, invocation)
}
