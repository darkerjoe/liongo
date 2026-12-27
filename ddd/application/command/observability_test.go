// +----------------------------------------------------------------------
// | darkerjoe [ TheNightGaveMeBlackEyes,ButIUseThemToSearchForLight ]
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Author: darkerjoe <xujoehall@gmail.com> | <gzxuchao@163.com>
// +----------------------------------------------------------------------
// | Description: Command metrics and tracing middleware tests
// +----------------------------------------------------------------------
package command

import (
	"context"
	"errors"
	"testing"
)

type obsCommand struct{ name string }

func (c obsCommand) CommandName() string { return c.name }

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

func TestCommandMetricsMiddleware(t *testing.T) {
	handler := HandlerFunc(func(context.Context, Command) error { return nil })
	metrics := &obsMetrics{}
	if err := MetricsMiddleware(metrics)(handler).Handle(context.Background(), obsCommand{"create"}); err != nil {
		t.Fatal(err)
	}
	if metrics.counters != 1 || metrics.tags["command"] != "create" || metrics.tags["result"] != "ok" {
		t.Fatalf("metrics tags=%v counters=%d", metrics.tags, metrics.counters)
	}
	failing := HandlerFunc(func(context.Context, Command) error { return errors.New("failed") })
	if err := MetricsMiddleware(metrics)(failing).Handle(context.Background(), obsCommand{"create"}); err == nil {
		t.Fatal("failing handler should return error")
	}
	if metrics.tags["result"] != "error" {
		t.Fatalf("error tags=%v", metrics.tags)
	}
	if err := MetricsMiddleware(nil)(handler).Handle(context.Background(), nil); err != nil {
		t.Fatalf("nil metrics middleware error=%v", err)
	}
}

func TestCommandTraceMiddleware(t *testing.T) {
	handler := HandlerFunc(func(context.Context, Command) error { return nil })
	if err := TraceMiddleware(nil)(handler).Handle(context.Background(), obsCommand{"create"}); err != nil {
		t.Fatal(err)
	}
	if err := TraceMiddleware(nil)(handler).Handle(context.Background(), nil); err != nil {
		t.Fatal(err)
	}
	tracer := &obsTracer{}
	if err := TraceMiddleware(tracer)(handler).Handle(context.Background(), obsCommand{"create"}); err != nil {
		t.Fatal(err)
	}
	if len(tracer.names) != 1 || tracer.names[0] != "command:create" {
		t.Fatalf("tracer names=%v", tracer.names)
	}
	failing := HandlerFunc(func(context.Context, Command) error { return errors.New("failed") })
	if err := TraceMiddleware(tracer)(failing).Handle(context.Background(), obsCommand{"create"}); err == nil {
		t.Fatal("failing handler should return error")
	}
}
