// +----------------------------------------------------------------------
// | darkerjoe [ TheNightGaveMeBlackEyes,ButIUseThemToSearchForLight ]
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Author: darkerjoe <xujoehall@gmail.com> | <gzxuchao@163.com>
// +----------------------------------------------------------------------
// | Description: Query metrics and tracing middleware tests
// +----------------------------------------------------------------------
package query

import (
	"context"
	"errors"
	"testing"
)

type obsQuery struct{ name string }

func (q obsQuery) QueryName() string { return q.name }

type obsMetrics struct {
	counters int
	tags     map[string]string
}

func (m *obsMetrics) Counter(_ string, _ int64, tags map[string]string) {
	m.counters++
	m.tags = tags
}
func (m *obsMetrics) Histogram(string, float64, map[string]string) {}
func (m *obsMetrics) Gauge(string, float64, map[string]string)     {}

type obsTracer struct{ names []string }

func (t *obsTracer) Start(ctx context.Context, name string) (context.Context, func(error)) {
	t.names = append(t.names, name)
	return ctx, func(error) {}
}

func TestQueryMetricsMiddleware(t *testing.T) {
	handler := HandlerFunc(func(context.Context, Query) (any, error) { return "ok", nil })
	metrics := &obsMetrics{}
	result, err := MetricsMiddleware(metrics)(handler).Handle(context.Background(), obsQuery{"list"})
	if err != nil || result != "ok" {
		t.Fatalf("result=%v err=%v", result, err)
	}
	if metrics.counters != 1 || metrics.tags["query"] != "list" || metrics.tags["result"] != "ok" {
		t.Fatalf("metrics tags=%v counters=%d", metrics.tags, metrics.counters)
	}
	failing := HandlerFunc(func(context.Context, Query) (any, error) { return nil, errors.New("failed") })
	if _, err := MetricsMiddleware(metrics)(failing).Handle(context.Background(), obsQuery{"list"}); err == nil {
		t.Fatal("failing handler should return error")
	}
	if metrics.tags["result"] != "error" {
		t.Fatalf("error tags=%v", metrics.tags)
	}
	if _, err := MetricsMiddleware(nil)(handler).Handle(context.Background(), nil); err != nil {
		t.Fatalf("nil metrics middleware error=%v", err)
	}
}

func TestQueryTraceMiddleware(t *testing.T) {
	handler := HandlerFunc(func(context.Context, Query) (any, error) { return "ok", nil })
	if _, err := TraceMiddleware(nil)(handler).Handle(context.Background(), obsQuery{"list"}); err != nil {
		t.Fatal(err)
	}
	if _, err := TraceMiddleware(nil)(handler).Handle(context.Background(), nil); err != nil {
		t.Fatal(err)
	}
	tracer := &obsTracer{}
	if _, err := TraceMiddleware(tracer)(handler).Handle(context.Background(), obsQuery{"list"}); err != nil {
		t.Fatal(err)
	}
	if len(tracer.names) != 1 || tracer.names[0] != "query:list" {
		t.Fatalf("tracer names=%v", tracer.names)
	}
	failing := HandlerFunc(func(context.Context, Query) (any, error) { return nil, errors.New("failed") })
	if _, err := TraceMiddleware(tracer)(failing).Handle(context.Background(), obsQuery{"list"}); err == nil {
		t.Fatal("failing handler should return error")
	}
}
