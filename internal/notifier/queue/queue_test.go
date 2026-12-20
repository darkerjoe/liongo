// +----------------------------------------------------------------------
// | darkerjoe [ TheNightGaveMeBlackEyes,ButIUseThemToSearchForLight ]
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Author: darkerjoe <xujoehall@gmail.com> | <gzxuchao@163.com>
// +----------------------------------------------------------------------
// | Description: 通知队列测试
// +----------------------------------------------------------------------

package queue

import (
	"context"
	"errors"
	"sync"
	"testing"
	"time"

	"github.com/darkerjoe/liongo/v8/core"
)

type fakeNotifier struct {
	mu     sync.Mutex
	sent   int
	fail   int
	gate   chan struct{}
	closed bool
}

func (f *fakeNotifier) Channel() string { return "fake" }

func (f *fakeNotifier) Send(ctx context.Context, msg core.Message) error {
	if f.gate != nil {
		<-f.gate
	}
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.fail > 0 {
		f.fail--
		return errors.New("boom")
	}
	f.sent++
	return nil
}

func TestQueueDelivers(t *testing.T) {
	fake := &fakeNotifier{}
	q := New(fake, Options{Workers: 2, Buffer: 8, Retry: 0, RetryDelay: 10, Timeout: 1})
	defer q.Close(context.Background())

	for i := 0; i < 5; i++ {
		if err := q.Send(context.Background(), core.Message{Body: "x"}); err != nil {
			t.Fatal(err)
		}
	}

	deadline := time.Now().Add(2 * time.Second)
	for q.Stats().Sent < 5 && time.Now().Before(deadline) {
		time.Sleep(10 * time.Millisecond)
	}
	stats := q.Stats()
	if stats.Sent != 5 || stats.Enqueued != 5 {
		t.Fatalf("stats = %+v", stats)
	}
}

func TestQueueRetry(t *testing.T) {
	fake := &fakeNotifier{fail: 1}
	q := New(fake, Options{Workers: 1, Buffer: 4, Retry: 1, RetryDelay: 10, Timeout: 1})
	defer q.Close(context.Background())

	if err := q.Send(context.Background(), core.Message{Body: "x"}); err != nil {
		t.Fatal(err)
	}
	deadline := time.Now().Add(2 * time.Second)
	for q.Stats().Sent == 0 && time.Now().Before(deadline) {
		time.Sleep(10 * time.Millisecond)
	}
	if q.Stats().Sent != 1 {
		t.Fatalf("重试后应成功, stats = %+v", q.Stats())
	}
}

func TestQueueFullDrop(t *testing.T) {
	gate := make(chan struct{})
	fake := &fakeNotifier{gate: gate}
	q := New(fake, Options{Workers: 1, Buffer: 1, Retry: 0, Timeout: 1})
	defer func() {
		close(gate)
		_ = q.Close(context.Background())
	}()

	// 第一条被 worker 取走, 第二条占满 buffer, 第三条应被丢弃
	_ = q.Send(context.Background(), core.Message{Body: "1"})
	time.Sleep(50 * time.Millisecond)
	_ = q.Send(context.Background(), core.Message{Body: "2"})
	if err := q.Send(context.Background(), core.Message{Body: "3"}); !errors.Is(err, ErrFull) {
		t.Fatalf("第三条应返回 ErrFull, got %v", err)
	}
	if q.Stats().Dropped != 1 {
		t.Fatalf("stats = %+v", q.Stats())
	}
}

func TestQueueCloseRejects(t *testing.T) {
	fake := &fakeNotifier{}
	q := New(fake, Options{Workers: 1, Buffer: 1, Timeout: 1})
	if err := q.Close(context.Background()); err != nil {
		t.Fatal(err)
	}
	if err := q.Send(context.Background(), core.Message{}); !errors.Is(err, ErrClosed) {
		t.Fatalf("关闭后 Send 应返回 ErrClosed, got %v", err)
	}
}
