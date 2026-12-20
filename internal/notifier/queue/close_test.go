// +----------------------------------------------------------------------
// | darkerjoe [ TheNightGaveMeBlackEyes,ButIUseThemToSearchForLight ]
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Author: darkerjoe <xujoehall@gmail.com> | <gzxuchao@163.com>
// +----------------------------------------------------------------------
// | Description: 队列关闭竞态与排空测试
// +----------------------------------------------------------------------

package queue

import (
	"context"
	"sync"
	"testing"

	"github.com/darkerjoe/liongo/v8/core"
)

func TestQueueCloseDuringSend(t *testing.T) {
	for round := 0; round < 20; round++ {
		fake := &fakeNotifier{}
		q := New(fake, Options{Workers: 2, Buffer: 4, Retry: 0, Timeout: 1})

		var wg sync.WaitGroup
		for i := 0; i < 8; i++ {
			wg.Add(1)
			go func() {
				defer wg.Done()
				for j := 0; j < 30; j++ {
					_ = q.Send(context.Background(), core.Message{Body: "x"})
				}
			}()
		}
		_ = q.Close(context.Background())
		wg.Wait()
	}
}

func TestQueueCloseDrains(t *testing.T) {
	fake := &fakeNotifier{}
	q := New(fake, Options{Workers: 1, Buffer: 8, Retry: 0, Timeout: 1})

	for i := 0; i < 5; i++ {
		if err := q.Send(context.Background(), core.Message{Body: "x"}); err != nil {
			t.Fatal(err)
		}
	}
	if err := q.Close(context.Background()); err != nil {
		t.Fatal(err)
	}
	if got := q.Stats().Sent; got != 5 {
		t.Fatalf("Close 应排空队列, Sent=%d", got)
	}
}
