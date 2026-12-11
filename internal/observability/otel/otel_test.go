// +----------------------------------------------------------------------
// | darkerjoe [ TheNightGaveMeBlackEyes,ButIUseThemToSearchForLight ]
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Author: darkerjoe <xujoehall@gmail.com> | <gzxuchao@163.com>
// +----------------------------------------------------------------------
// | Description: OTel 桥接与 traceparent 测试
// +----------------------------------------------------------------------

package otel

import (
	"context"
	"errors"
	"net/http"
	"testing"
)

type fakeSpan struct {
	ended bool
	err   error
	attrs map[string]any
}

func (s *fakeSpan) End()                          { s.ended = true }
func (s *fakeSpan) SetAttr(key string, value any) { s.attrs[key] = value }
func (s *fakeSpan) RecordError(err error)         { s.err = err }

type fakeStarter struct {
	span *fakeSpan
}

func (f *fakeStarter) Start(ctx context.Context, name string) (context.Context, Span) {
	return ctx, f.span
}

func TestTracerAdapter(t *testing.T) {
	span := &fakeSpan{attrs: make(map[string]any)}
	tracer := New(&fakeStarter{span: span})

	_, end := tracer.Start(context.Background(), "http.request")
	end(errors.New("boom"))
	if !span.ended {
		t.Error("End 未被调用")
	}
	if span.err == nil {
		t.Error("RecordError 未被调用")
	}
}

func TestTraceParentRoundTrip(t *testing.T) {
	trace := NewTraceContext()
	if len(trace.TraceID) != 32 || len(trace.SpanID) != 16 {
		t.Fatalf("trace = %+v", trace)
	}
	parsed, ok := ParseTraceParent(trace.String())
	if !ok || parsed.TraceID != trace.TraceID || parsed.SpanID != trace.SpanID || !parsed.Sampled {
		t.Fatalf("parsed = %+v, ok=%v", parsed, ok)
	}
}

func TestTraceParentInvalid(t *testing.T) {
	for _, value := range []string{
		"",
		"00-abc-def-01",
		"01-4bf92f3577b34da6a3ce929d0e0e4736-00f067aa0ba902b7-01",
		"00-00000000000000000000000000000000-00f067aa0ba902b7-01",
	} {
		if _, ok := ParseTraceParent(value); ok {
			t.Errorf("非法 traceparent 被接受: %s", value)
		}
	}
}

func TestInjectExtract(t *testing.T) {
	trace := NewTraceContext()
	ctx := WithTraceContext(context.Background(), trace)
	header := http.Header{}
	Inject(ctx, header)

	if header.Get("traceparent") != trace.String() {
		t.Errorf("header = %q", header.Get("traceparent"))
	}
	extracted := Extract(context.Background(), header)
	got, ok := TraceContextFrom(extracted)
	if !ok || got.TraceID != trace.TraceID {
		t.Fatalf("got = %+v, ok=%v", got, ok)
	}
}
