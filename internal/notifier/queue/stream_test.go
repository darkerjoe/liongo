// +----------------------------------------------------------------------
// | darkerjoe [ TheNightGaveMeBlackEyes,ButIUseThemToSearchForLight ]
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Author: darkerjoe <xujoehall@gmail.com> | <gzxuchao@163.com>
// +----------------------------------------------------------------------
// | Description: Redis Streams 通知队列测试
// +----------------------------------------------------------------------

package queue

import (
	"context"
	"testing"
	"time"

	"github.com/darkerjoe/liongo/v8/core"
	"github.com/darkerjoe/liongo/v8/internal/x/redisx"
	"github.com/darkerjoe/liongo/v8/internal/x/redisx/redistest"
)

func newStreamQueue(t *testing.T, server *redistest.Server, inner core.Notifier) *StreamQueue {
	t.Helper()
	client := redisx.New(redisx.Config{Addr: server.Addr, Timeout: time.Second})
	queue, err := NewStream(inner, client, StreamOptions{
		Stream: "test:notify", Group: "g1", Batch: 10, BlockMS: 50,
		Retry: 0, Timeout: 1,
	})
	if err != nil {
		t.Fatal(err)
	}
	return queue
}

func TestStreamQueueSendAndConsume(t *testing.T) {
	server := redistest.Start(t)
	defer server.Close()

	fake := &fakeNotifier{}
	q := newStreamQueue(t, server, fake)
	defer q.Close(context.Background())

	for i := 0; i < 3; i++ {
		if err := q.Send(context.Background(), core.Message{Body: "x"}); err != nil {
			t.Fatal(err)
		}
	}

	deadline := time.Now().Add(3 * time.Second)
	for q.Stats().Sent < 3 && time.Now().Before(deadline) {
		time.Sleep(20 * time.Millisecond)
	}
	if got := q.Stats().Sent; got != 3 {
		t.Fatalf("Sent = %d, want 3 (stats=%+v)", got, q.Stats())
	}
}

func TestStreamQueueConsumesPreExisting(t *testing.T) {
	server := redistest.Start(t)
	defer server.Close()

	payload := `{"channel":"fake","body":"old"}`
	server.AddStream("test:notify", map[string]string{"payload": payload})

	fake := &fakeNotifier{}
	q := newStreamQueue(t, server, fake)
	defer q.Close(context.Background())

	deadline := time.Now().Add(3 * time.Second)
	for q.Stats().Sent < 1 && time.Now().Before(deadline) {
		time.Sleep(20 * time.Millisecond)
	}
	if q.Stats().Sent != 1 {
		t.Fatalf("历史消息未被消费: %+v", q.Stats())
	}
}

func TestParseStreamMessages(t *testing.T) {
	reply := []any{
		[]any{
			"test:notify",
			[]any{
				[]any{"1-0", []any{"payload", `{"body":"a"}`}},
				[]any{"2-0", []any{"payload", `{"body":"b"}`}},
			},
		},
	}
	messages := parseStreamMessages(reply)
	if len(messages) != 2 || messages[0].ID != "1-0" {
		t.Fatalf("messages = %+v", messages)
	}
}
