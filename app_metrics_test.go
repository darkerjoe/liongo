// +----------------------------------------------------------------------
// | darkerjoe [ TheNightGaveMeBlackEyes,ButIUseThemToSearchForLight ]
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Author: darkerjoe <gzxuchao@163.com>
// +----------------------------------------------------------------------
// | Description: 装配层可观测性测试
// +----------------------------------------------------------------------
package liongo

import (
	"net/http/httptest"
	"testing"

	"github.com/darkerjoe/liongo/core"
)

type fakeMetrics struct {
	counters   int
	histograms int
}

func (f *fakeMetrics) Counter(name string, delta int64, tags map[string]string)     { f.counters++ }
func (f *fakeMetrics) Histogram(name string, value float64, tags map[string]string) { f.histograms++ }
func (f *fakeMetrics) Gauge(name string, value float64, tags map[string]string)     {}

func TestAppMetricsOnNotFound(t *testing.T) {
	table := NewRouteTable()
	table.Route(core.RouteArgs{
		Pattern: "/ping",
		Method:  "GET",
		Handler: func(req core.Request, res core.Response) {
			_ = res.SetData("pong").Send()
		},
	})
	if err := table.Builder(); err != nil {
		t.Fatal(err)
	}

	metrics := &fakeMetrics{}
	app, err := New(Options{Table: table, Metrics: metrics})
	if err != nil {
		t.Fatal(err)
	}

	recorder := httptest.NewRecorder()
	app.Handler().ServeHTTP(recorder, httptest.NewRequest("GET", "/en/app/demo/nope", nil))
	if recorder.Code != 404 {
		t.Fatalf("status = %d, want 404", recorder.Code)
	}
	if metrics.counters == 0 {
		t.Fatal("404 也应上报请求指标")
	}
}

func TestAppMetrics(t *testing.T) {
	table := NewRouteTable()
	table.Route(core.RouteArgs{
		Pattern: "/ping",
		Method:  "GET",
		Handler: func(req core.Request, res core.Response) {
			_ = res.SetData("pong").Send()
		},
	})
	if err := table.Builder(); err != nil {
		t.Fatal(err)
	}

	metrics := &fakeMetrics{}
	app, err := New(Options{Table: table, Metrics: metrics})
	if err != nil {
		t.Fatal(err)
	}

	app.Handler().ServeHTTP(httptest.NewRecorder(), httptest.NewRequest("GET", "/healthz", nil))
	if metrics.counters == 0 || metrics.histograms == 0 {
		t.Fatalf("指标未上报: counters=%d histograms=%d", metrics.counters, metrics.histograms)
	}
}
