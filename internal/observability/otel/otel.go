// +----------------------------------------------------------------------
// | darkerjoe [ TheNightGaveMeBlackEyes,ButIUseThemToSearchForLight ]
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Author: darkerjoe <xujoehall@gmail.com> | <gzxuchao@163.com>
// +----------------------------------------------------------------------
// | Description: OTel 桥接(W3C traceparent + Span 接口), 不依赖 otel-sdk
// +----------------------------------------------------------------------
package otel

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"net/http"
	"strings"

	"github.com/darkerjoe/liongo/v8/core"
)

// Span 最小 Span 接口, 由使用方用官方 SDK 实现
type Span interface {
	End()
	SetAttr(key string, value any)
	RecordError(err error)
}

// Starter 最小 TracerProvider 接口
type Starter interface {
	Start(ctx context.Context, name string) (context.Context, Span)
}

// Tracer 实现 core.Tracer
type Tracer struct {
	starter Starter
}

// New 创建 OTel 桥接 Tracer
func New(starter Starter) *Tracer {
	return &Tracer{starter: starter}
}

// Start 开始 span, 返回结束函数
func (t *Tracer) Start(ctx context.Context, name string) (context.Context, func(error)) {
	if t.starter == nil {
		return ctx, func(error) {}
	}
	spanCtx, span := t.starter.Start(ctx, name)
	return spanCtx, func(err error) {
		if err != nil {
			span.RecordError(err)
		}
		span.End()
	}
}

// TraceContext W3C trace 上下文
type TraceContext struct {
	TraceID string // 32 位十六进制
	SpanID  string // 16 位十六进制
	Sampled bool
}

// NewTraceContext 生成新的 trace 上下文
func NewTraceContext() TraceContext {
	traceID := make([]byte, 16)
	spanID := make([]byte, 8)
	_, _ = rand.Read(traceID)
	_, _ = rand.Read(spanID)
	return TraceContext{
		TraceID: hex.EncodeToString(traceID),
		SpanID:  hex.EncodeToString(spanID),
		Sampled: true,
	}
}

// String 输出 traceparent
func (t TraceContext) String() string {
	flags := "00"
	if t.Sampled {
		flags = "01"
	}
	return "00-" + t.TraceID + "-" + t.SpanID + "-" + flags
}

// ParseTraceParent 解析 traceparent
func ParseTraceParent(value string) (TraceContext, bool) {
	parts := strings.Split(strings.TrimSpace(value), "-")
	if len(parts) != 4 || parts[0] != "00" {
		return TraceContext{}, false
	}
	if len(parts[1]) != 32 || len(parts[2]) != 16 || len(parts[3]) != 2 {
		return TraceContext{}, false
	}
	if _, err := hex.DecodeString(parts[1]); err != nil {
		return TraceContext{}, false
	}
	if _, err := hex.DecodeString(parts[2]); err != nil {
		return TraceContext{}, false
	}
	if parts[1] == strings.Repeat("0", 32) || parts[2] == strings.Repeat("0", 16) {
		return TraceContext{}, false
	}
	return TraceContext{TraceID: parts[1], SpanID: parts[2], Sampled: parts[3] == "01"}, true
}

// ctxKey context 键
type ctxKey struct{}

// WithTraceContext 写入 context
func WithTraceContext(ctx context.Context, trace TraceContext) context.Context {
	return context.WithValue(ctx, ctxKey{}, trace)
}

// TraceContextFrom 从 context 读取
func TraceContextFrom(ctx context.Context) (TraceContext, bool) {
	trace, ok := ctx.Value(ctxKey{}).(TraceContext)
	return trace, ok
}

// Inject 注入 traceparent 请求头
func Inject(ctx context.Context, header http.Header) {
	if trace, ok := TraceContextFrom(ctx); ok {
		header.Set("traceparent", trace.String())
	}
}

// Extract 从请求头提取 traceparent
func Extract(ctx context.Context, header http.Header) context.Context {
	trace, ok := ParseTraceParent(header.Get("traceparent"))
	if !ok {
		return ctx
	}
	return WithTraceContext(ctx, trace)
}

var _ core.Tracer = (*Tracer)(nil)
