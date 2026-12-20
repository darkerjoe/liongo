// +----------------------------------------------------------------------
// | darkerjoe [ TheNightGaveMeBlackEyes,ButIUseThemToSearchForLight ]
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Author: darkerjoe <xujoehall@gmail.com> | <gzxuchao@163.com>
// +----------------------------------------------------------------------
// | Description: 通知队列: 给任意 Notifier 增加异步、重试与背压
// +----------------------------------------------------------------------
package queue

import (
	"context"
	"errors"
	"sync"
	"sync/atomic"
	"time"

	"github.com/darkerjoe/liongo/v8/core"
)

// Options 队列配置
type Options struct {
	Workers    int // 并发消费者, 默认 2
	Buffer     int // 队列容量, 默认 256
	Retry      int // 失败重试次数, 默认 2
	RetryDelay int // 重试间隔(毫秒), 默认 500
	Timeout    int // 单次发送超时(秒), 默认 10
}

// Stats 队列统计
type Stats struct {
	Enqueued int64 // 入队成功
	Sent     int64 // 发送成功
	Failed   int64 // 最终失败
	Dropped  int64 // 队列满丢弃
	Pending  int   // 当前积压
}

// ErrClosed 队列已关闭
var ErrClosed = errors.New("notifier.queue: closed")

// ErrFull 队列已满
var ErrFull = errors.New("notifier.queue: full")

// Queue 异步通知队列(装饰器)
type Queue struct {
	inner  core.Notifier
	opts   Options
	ch     chan core.Message
	stop   chan struct{}
	wg     sync.WaitGroup
	mu     sync.RWMutex
	closed bool
	stats  Stats
}

// New 创建队列并启动消费者
func New(inner core.Notifier, opts Options) *Queue {
	if opts.Workers <= 0 {
		opts.Workers = 2
	}
	if opts.Buffer <= 0 {
		opts.Buffer = 256
	}
	if opts.Retry < 0 {
		opts.Retry = 0
	}
	if opts.RetryDelay <= 0 {
		opts.RetryDelay = 500
	}
	if opts.Timeout <= 0 {
		opts.Timeout = 10
	}
	queue := &Queue{
		inner: inner,
		opts:  opts,
		ch:    make(chan core.Message, opts.Buffer),
		stop:  make(chan struct{}),
	}
	for i := 0; i < opts.Workers; i++ {
		queue.wg.Add(1)
		go queue.worker()
	}
	return queue
}

// Channel 透传底层渠道名
func (q *Queue) Channel() string {
	if q.inner == nil {
		return "queue"
	}
	return q.inner.Channel()
}

// Send 入队(非阻塞); 队列满时丢弃并返回 ErrFull
// 全程持读锁, 与 Close 的写锁互斥, 避免"向已关闭 channel 发送"
func (q *Queue) Send(ctx context.Context, msg core.Message) error {
	q.mu.RLock()
	defer q.mu.RUnlock()
	if q.closed {
		return ErrClosed
	}

	select {
	case q.ch <- msg:
		atomic.AddInt64(&q.stats.Enqueued, 1)
		return nil
	default:
		atomic.AddInt64(&q.stats.Dropped, 1)
		return ErrFull
	}
}

// Stats 返回统计
func (q *Queue) Stats() Stats {
	stats := Stats{
		Enqueued: atomic.LoadInt64(&q.stats.Enqueued),
		Sent:     atomic.LoadInt64(&q.stats.Sent),
		Failed:   atomic.LoadInt64(&q.stats.Failed),
		Dropped:  atomic.LoadInt64(&q.stats.Dropped),
		Pending:  len(q.ch),
	}
	return stats
}

// Close 停止接收并等待队列排空; ctx 到期立即返回
func (q *Queue) Close(ctx context.Context) error {
	q.mu.Lock()
	if q.closed {
		q.mu.Unlock()
		return nil
	}
	q.closed = true
	close(q.stop)
	q.mu.Unlock()

	done := make(chan struct{})
	go func() {
		q.wg.Wait()
		close(done)
	}()
	select {
	case <-done:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

// worker 消费循环
func (q *Queue) worker() {
	defer q.wg.Done()
	for {
		select {
		case msg := <-q.ch:
			q.deliver(msg)
		case <-q.stop:
			// 排空剩余消息后退出
			for {
				select {
				case msg := <-q.ch:
					q.deliver(msg)
				default:
					return
				}
			}
		}
	}
}

// deliver 带重试的发送
func (q *Queue) deliver(msg core.Message) {
	var lastErr error
	for attempt := 0; attempt <= q.opts.Retry; attempt++ {
		sendCtx, cancel := context.WithTimeout(context.Background(), time.Duration(q.opts.Timeout)*time.Second)
		lastErr = q.inner.Send(sendCtx, msg)
		cancel()
		if lastErr == nil {
			atomic.AddInt64(&q.stats.Sent, 1)
			return
		}
		time.Sleep(time.Duration(q.opts.RetryDelay) * time.Millisecond)
	}
	atomic.AddInt64(&q.stats.Failed, 1)
}
