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

package mq

import (
	"context"
	"testing"

	"github.com/darkerjoe/liongo/v8/core"
)

type fakeConsumer struct {
	message Message
	ack     bool
	retry   bool
}

func (f *fakeConsumer) Consume(ctx context.Context, handler Handler) error {
	ack, retry, err := handler(ctx, f.message)
	f.ack = ack
	f.retry = retry
	return err
}

func TestNewRequiresConsumer(t *testing.T) {
	if _, err := New(map[string]any{}); err == nil {
		t.Fatal("missing consumer should fail")
	}
}

func TestRunDispatches(t *testing.T) {
	consumer := &fakeConsumer{message: Message{
		ID: "m1", Topic: "tasks", Action: "task.created", Payload: "p",
	}}
	entry, err := New(map[string]any{"consumer": consumer})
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
	if !consumer.ack || consumer.retry {
		t.Fatalf("ack=%v retry=%v", consumer.ack, consumer.retry)
	}
}

func TestRunRetry(t *testing.T) {
	consumer := &fakeConsumer{message: Message{ID: "m2", Action: "task.created"}}
	entry, err := New(map[string]any{"consumer": consumer})
	if err != nil {
		t.Fatal(err)
	}
	err = entry.Run(context.Background(), dispatcherFunc(func(context.Context, core.Invocation) (core.Reply, error) {
		return core.Reply{Code: "retry", Attributes: map[string]any{"mq.ack": 0, "mq.retry": 1}}, nil
	}))
	if err != nil {
		t.Fatal(err)
	}
	if consumer.ack || !consumer.retry {
		t.Fatalf("ack=%v retry=%v", consumer.ack, consumer.retry)
	}
}

type dispatcherFunc func(context.Context, core.Invocation) (core.Reply, error)

func (f dispatcherFunc) Dispatch(ctx context.Context, invocation core.Invocation) (core.Reply, error) {
	return f(ctx, invocation)
}
