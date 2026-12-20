// +----------------------------------------------------------------------
// | darkerjoe [ TheNightGaveMeBlackEyes,ButIUseThemToSearchForLight ]
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Author: darkerjoe <xujoehall@gmail.com> | <gzxuchao@163.com>
// +----------------------------------------------------------------------
// | Description: base 驱动基类
// +----------------------------------------------------------------------
package logger

import (
	"bytes"
	"context"
	"log/slog"
	"math/rand/v2"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/darkerjoe/liongo/v8/core"
)

type base struct {
	mu            sync.Mutex              // 保护 recordBuf
	wg            sync.WaitGroup          // 定时刷新协程等待
	recordBuf     bytes.Buffer            // 日志记录缓存(字节)
	flushTicker   *time.Ticker            // 定时刷新
	stopChan      chan struct{}           // 停止 channel
	recordHandler map[string]slog.Handler // 日志处理句柄键/值映射
	flushInterval int                     // 定时刷新间隔(毫秒), 为 0 时不进行定时
	maxBatch      int                     // 缓冲字节阈值, 达到即刷新
	sampleRate    int                     // 采样率(0-100), 0 表示不采样
	recordLevel   slog.Level              // 日志记录起始级别
	recordSource  bool                    // 是否计算日志语句的源代码位置
	recordType    string                  // 记录内容格式, 支持 json/text
	recordCtx     context.Context         // 处理上下文
	subclass      subclass                // 子类 abstract 接口
	logger        *slog.Logger            // slog.Logger 对象

	hooks    []core.LogHook // 日志钩子
	hookSem  chan struct{}  // 钩子并发信号量
	hookDrop int64          // 因队列满被丢弃的钩子调用数
}

// lockedWriter 让 slog 写缓冲时与 Flush 使用同一把锁
type lockedWriter struct {
	b *base
}

func (w lockedWriter) Write(data []byte) (int, error) {
	w.b.mu.Lock()
	defer w.b.mu.Unlock()
	return w.b.recordBuf.Write(data)
}

// Initialize 初始化方法
func (b *base) Initialize(opts opts) {
	b.stopChan = make(chan struct{})

	b.flushInterval = opts.GetFlushInterval()
	b.maxBatch = opts.GetMaxBatch()
	b.sampleRate = opts.GetSampleRate()

	b.recordLevel = LevelTrace
	if configLevel, exist := LevelNameToLevelType[strings.ToLower(opts.GetLevel())]; exist {
		b.recordLevel = configLevel
	}
	b.recordSource = opts.GetIsSource()
	b.recordType = strings.ToLower(opts.GetContentType())
	b.recordCtx = opts.GetCtx()

	attr := func(groups []string, a slog.Attr) slog.Attr {
		if a.Key == slog.LevelKey {
			level := a.Value.Any().(slog.Level) // 断言成 slog.Level
			customlevelLabel, exist := CustomLevelName[level]
			if !exist {
				customlevelLabel = level.String()
			}
			a.Value = slog.StringValue(strings.ToUpper(customlevelLabel))
		}
		return a
	}
	writer := lockedWriter{b: b}
	b.recordHandler = map[string]slog.Handler{
		"text": slog.NewTextHandler(
			writer,
			&slog.HandlerOptions{
				Level:       b.recordLevel,
				AddSource:   b.recordSource,
				ReplaceAttr: attr,
			},
		),
		"json": slog.NewJSONHandler(
			writer,
			&slog.HandlerOptions{
				Level:       b.recordLevel,
				AddSource:   b.recordSource,
				ReplaceAttr: attr,
			},
		),
	}
	b.logger = slog.New(b.recordHandler[b.recordType])
	b.hookSem = make(chan struct{}, 64)
}

// Flush 刷新缓冲区: 锁内交换缓冲, 锁外执行写盘/发信
func (b *base) Flush() error {
	b.mu.Lock()
	if b.recordBuf.Len() == 0 {
		b.mu.Unlock()
		return nil
	}
	var cpRecordBuf bytes.Buffer
	cpRecordBuf = b.recordBuf
	b.recordBuf.Reset()
	write := b.subclass.abWrite
	b.mu.Unlock()

	if write == nil {
		return nil
	}
	// 网络/磁盘 IO 不持锁, 避免慢 IO 阻塞全部日志写入
	return write(cpRecordBuf)
}

// Write 默认实现: 立即刷新
func (b *base) Write() error {
	return b.Flush()
}

// startTicker 启动定时刷新, 必须在 Initialize 之后调用
func (b *base) startTicker() {
	if b.flushInterval <= 0 || b.flushTicker != nil {
		return
	}
	if b.stopChan == nil {
		b.stopChan = make(chan struct{})
	}
	b.flushTicker = time.NewTicker(time.Duration(b.flushInterval) * time.Millisecond)
	b.wg.Add(1)
	go func() {
		defer b.wg.Done()
		for {
			select {
			case <-b.flushTicker.C:
				_ = b.Flush()
			case <-b.stopChan:
				return
			}
		}
	}()
}

// stopTicker 停止定时刷新, 可重复调用
func (b *base) stopTicker() {
	if b.flushTicker == nil {
		return
	}
	b.flushTicker.Stop()
	if b.stopChan != nil {
		select {
		case <-b.stopChan:
		default:
			close(b.stopChan)
		}
	}
	b.wg.Wait()
	b.flushTicker = nil
}

// Close 默认实现: 停止定时器并刷新剩余日志
func (b *base) Close() error {
	b.stopTicker()
	return b.Flush()
}

// Log 返回日志对象, 由用户自由定义
func (b *base) Log() *slog.Logger {
	return b.logger
}

// Record 记录日志, 需提供日志级别, 建议使用快捷方法
func (b *base) Record(typ string, msg string, args ...any) bool {
	level, exist := LevelNameToLevelType[strings.ToLower(typ)]
	if !exist {
		return false
	}
	b.logAt(level, msg, args...)
	return true
}

// logAt 统一记录入口: 采样判断 + 写缓冲 + 阈值刷新 + 触发钩子
func (b *base) logAt(level slog.Level, msg string, args ...any) {
	if !b.shouldSample(level) {
		return
	}
	b.logger.Log(b.recordCtx, level, msg, args...)
	b.afterLog()
	b.fireHooks(level, msg, args)
}

// AddHook 注册日志钩子
func (b *base) AddHook(hook core.LogHook) {
	if hook == nil {
		return
	}
	b.mu.Lock()
	defer b.mu.Unlock()
	b.hooks = append(b.hooks, hook)
}

// fireHooks 异步触发钩子: panic 隔离, 队列满则丢弃并计数
func (b *base) fireHooks(level slog.Level, msg string, args []any) {
	b.mu.Lock()
	if len(b.hooks) == 0 {
		b.mu.Unlock()
		return
	}
	hooks := make([]core.LogHook, len(b.hooks))
	copy(hooks, b.hooks)
	b.mu.Unlock()

	attrs := make(map[string]any, len(args)/2)
	for i := 0; i+1 < len(args); i += 2 {
		key, ok := args[i].(string)
		if !ok {
			continue
		}
		attrs[key] = args[i+1]
	}
	levelName := strings.ToUpper(LevelLabel(level))

	for _, hook := range hooks {
		select {
		case b.hookSem <- struct{}{}:
			go func(h core.LogHook) {
				defer func() {
					<-b.hookSem
					_ = recover()
				}()
				h.OnRecord(levelName, msg, attrs)
			}(hook)
		default:
			atomic.AddInt64(&b.hookDrop, 1)
		}
	}
}

// HookDropped 返回因队列满被丢弃的钩子调用数
func (b *base) HookDropped() int64 {
	return atomic.LoadInt64(&b.hookDrop)
}

// LevelLabel 返回等级名(自定义等级用大写名)
func LevelLabel(level slog.Level) string {
	if label, exist := CustomLevelName[level]; exist {
		return label
	}
	return level.String()
}

// shouldSample 采样判断: Error 及以上、或未配置采样时总是记录
func (b *base) shouldSample(level slog.Level) bool {
	if b.sampleRate <= 0 || b.sampleRate >= 100 {
		return true
	}
	if level >= slog.LevelError {
		return true
	}
	return rand.IntN(100) < b.sampleRate
}

// afterLog 缓冲达到阈值时立即刷新
func (b *base) afterLog() {
	if b.maxBatch <= 0 {
		return
	}
	b.mu.Lock()
	need := b.recordBuf.Len() >= b.maxBatch
	b.mu.Unlock()
	if need {
		_ = b.Flush()
	}
}

// ---------- Custom Level Quick Method
func (b *base) Trace(msg string, args ...any) {
	b.logAt(LevelTrace, msg, args...)
}
func (b *base) Debug(msg string, args ...any) {
	b.logAt(slog.LevelDebug, msg, args...)
}
func (b *base) Info(msg string, args ...any) {
	b.logAt(slog.LevelInfo, msg, args...)
}
func (b *base) Notice(msg string, args ...any) {
	b.logAt(LevelNotice, msg, args...)
}
func (b *base) Warn(msg string, args ...any) {
	b.logAt(slog.LevelWarn, msg, args...)
}
func (b *base) Error(msg string, args ...any) {
	b.logAt(slog.LevelError, msg, args...)
}
func (b *base) Fatal(msg string, args ...any) {
	b.logAt(LevelFatal, msg, args...)
}
func (b *base) Emergency(msg string, args ...any) {
	b.logAt(LevelEmergency, msg, args...)
}

// ---------- helper function
// CountLine 统计 RecordBuf 的条数
func (b *base) countLine(buf bytes.Buffer) int {
	data := buf.Bytes()
	count := bytes.Count(data, []byte{'\n'})
	// 如果最后一行没有换行符但确实有内容
	if len(data) > 0 && data[len(data)-1] != '\n' {
		count++
	}
	return count
}
