// +----------------------------------------------------------------------
// | darkerjoe [ TheNightGaveMeBlackEyes,ButIUseThemToSearchForLight ]
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Author: darkerjoe <xujoehall@gmail.com> | <gzxuchao@163.com>
// +----------------------------------------------------------------------
// | Description: 基于 Redis Streams 的持久化通知队列(消费组 + ACK)
// +----------------------------------------------------------------------
package queue

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/darkerjoe/liongo/v8/core"
	"github.com/darkerjoe/liongo/v8/internal/x/redisx"
)

// StreamOptions Redis Streams 队列配置
type StreamOptions struct {
	Stream   string // stream key, 默认 liongo:notify
	Group    string // 消费组, 默认 liongo
	Consumer string // 消费者名, 默认 随机
	MaxLen   int    // 近似最大长度, 0 表示不限制
	Batch    int    // 每次读取条数, 默认 10
	BlockMS  int    // XREADGROUP BLOCK 毫秒, 默认 1000
	Retry    int    // 消费失败重试次数, 默认 2
	Timeout  int    // 单次发送超时(秒), 默认 10
}

// doer Redis 命令执行器(单机 Client 或集群 Cluster)
type doer interface {
	Do(ctx context.Context, args ...any) (any, error)
}

// StreamQueue Redis Streams 通知队列
type StreamQueue struct {
	inner  core.Notifier
	client doer
	opts   StreamOptions

	cancel context.CancelFunc
	wg     sync.WaitGroup
	stats  Stats
	mu     sync.RWMutex
	closed bool
}

// NewStream 创建 Streams 队列并启动消费者
func NewStream(inner core.Notifier, client doer, opts StreamOptions) (*StreamQueue, error) {
	if inner == nil {
		return nil, errors.New("notifier.queue: inner notifier is nil")
	}
	if client == nil {
		return nil, errors.New("notifier.queue: redis client is nil")
	}
	if opts.Stream == "" {
		opts.Stream = "liongo:notify"
	}
	if opts.Group == "" {
		opts.Group = "liongo"
	}
	if opts.Consumer == "" {
		opts.Consumer = "consumer-" + strconv.FormatInt(time.Now().UnixNano(), 36)
	}
	if opts.Batch <= 0 {
		opts.Batch = 10
	}
	if opts.BlockMS <= 0 {
		opts.BlockMS = 1000
	}
	if opts.Timeout <= 0 {
		opts.Timeout = 10
	}

	queue := &StreamQueue{inner: inner, client: client, opts: opts}
	if err := queue.createGroup(context.Background()); err != nil {
		return nil, err
	}

	ctx, cancel := context.WithCancel(context.Background())
	queue.cancel = cancel
	queue.wg.Add(1)
	go queue.consume(ctx)
	return queue, nil
}

// createGroup 创建消费组(已存在则忽略)
func (q *StreamQueue) createGroup(ctx context.Context) error {
	_, err := q.client.Do(ctx, "XGROUP", "CREATE", q.opts.Stream, q.opts.Group, "0", "MKSTREAM")
	if err == nil {
		return nil
	}
	// 仅吞掉"消费组已存在", 其它 Redis 错误(认证/权限/类型)必须上抛
	if _, ok := err.(redisx.RedisError); ok && strings.Contains(err.Error(), "BUSYGROUP") {
		return nil
	}
	return fmt.Errorf("notifier.queue: create group: %w", err)
}

// Channel 透传底层渠道名
func (q *StreamQueue) Channel() string {
	if q.inner == nil {
		return "queue"
	}
	return q.inner.Channel()
}

// Send 写入 Stream(持久化)
func (q *StreamQueue) Send(ctx context.Context, msg core.Message) error {
	q.mu.RLock()
	if q.closed {
		q.mu.RUnlock()
		return ErrClosed
	}
	q.mu.RUnlock()

	payload, err := json.Marshal(msg)
	if err != nil {
		return err
	}
	args := []any{"XADD", q.opts.Stream}
	if q.opts.MaxLen > 0 {
		args = append(args, "MAXLEN", "~", q.opts.MaxLen)
	}
	args = append(args, "*", "payload", string(payload))

	if _, err := q.client.Do(ctx, args...); err != nil {
		atomic.AddInt64(&q.stats.Dropped, 1)
		return err
	}
	atomic.AddInt64(&q.stats.Enqueued, 1)
	return nil
}

// Stats 返回统计
func (q *StreamQueue) Stats() Stats {
	return Stats{
		Enqueued: atomic.LoadInt64(&q.stats.Enqueued),
		Sent:     atomic.LoadInt64(&q.stats.Sent),
		Failed:   atomic.LoadInt64(&q.stats.Failed),
		Dropped:  atomic.LoadInt64(&q.stats.Dropped),
		Pending:  0, // 精确值需 XPENDING, 这里不查询
	}
}

// Close 停止消费并等待当前批次处理完
func (q *StreamQueue) Close(ctx context.Context) error {
	q.mu.Lock()
	if q.closed {
		q.mu.Unlock()
		return nil
	}
	q.closed = true
	q.mu.Unlock()

	if q.cancel != nil {
		q.cancel()
	}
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

// consume 消费循环
func (q *StreamQueue) consume(ctx context.Context) {
	defer q.wg.Done()
	for {
		select {
		case <-ctx.Done():
			return
		default:
		}

		reply, err := q.client.Do(ctx,
			"XREADGROUP", "GROUP", q.opts.Group, q.opts.Consumer,
			"COUNT", q.opts.Batch,
			"BLOCK", q.opts.BlockMS,
			"STREAMS", q.opts.Stream, ">",
		)
		if err != nil {
			if ctx.Err() != nil {
				return
			}
			// 空结果或临时错误, 稍微退避避免空转
			time.Sleep(50 * time.Millisecond)
			continue
		}
		for _, message := range parseStreamMessages(reply) {
			q.handle(ctx, message)
		}
	}
}

// handle 处理单条消息并 ACK
func (q *StreamQueue) handle(ctx context.Context, message streamMessage) {
	var msg core.Message
	if err := json.Unmarshal([]byte(message.Payload), &msg); err != nil {
		atomic.AddInt64(&q.stats.Failed, 1)
		q.ack(ctx, message.ID)
		return
	}

	var lastErr error
	for attempt := 0; attempt <= q.opts.Retry; attempt++ {
		sendCtx, cancel := context.WithTimeout(context.Background(), time.Duration(q.opts.Timeout)*time.Second)
		lastErr = q.inner.Send(sendCtx, msg)
		cancel()
		if lastErr == nil {
			atomic.AddInt64(&q.stats.Sent, 1)
			q.ack(ctx, message.ID)
			return
		}
		time.Sleep(200 * time.Millisecond)
	}
	// 最终失败: 记录并 ACK, 避免毒消息无限重投
	atomic.AddInt64(&q.stats.Failed, 1)
	q.ack(ctx, message.ID)
}

// ack 确认消息
func (q *StreamQueue) ack(ctx context.Context, id string) {
	_, _ = q.client.Do(ctx, "XACK", q.opts.Stream, q.opts.Group, id)
}

// streamMessage Stream 消息
type streamMessage struct {
	ID      string
	Payload string
}

// parseStreamMessages 解析 XREADGROUP 回复
// 结构: [ [streamKey, [ [id, [field, value, ...]], ... ]], ... ]
func parseStreamMessages(reply any) []streamMessage {
	streams, ok := reply.([]any)
	if !ok {
		return nil
	}
	var messages []streamMessage
	for _, stream := range streams {
		pair, ok := stream.([]any)
		if !ok || len(pair) < 2 {
			continue
		}
		entries, ok := pair[1].([]any)
		if !ok {
			continue
		}
		for _, entry := range entries {
			item, ok := entry.([]any)
			if !ok || len(item) < 2 {
				continue
			}
			id, _ := item[0].(string)
			fields, ok := item[1].([]any)
			if !ok {
				continue
			}
			message := streamMessage{ID: id}
			for i := 0; i+1 < len(fields); i += 2 {
				name, _ := fields[i].(string)
				value, _ := fields[i+1].(string)
				if name == "payload" {
					message.Payload = value
				}
			}
			messages = append(messages, message)
		}
	}
	return messages
}
