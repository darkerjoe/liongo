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
	"github.com/darkerjoe/liongo/apientry"
	"net/http/httptest"
	"testing"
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
	table.Route(apientry.RouteArgs{
		Pattern: "/ping",
		Method:  "GET",
		Handler: func(req apientry.Request, res apientry.Response) {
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

type recordingMetrics struct {
	names []string
	tags  []map[string]string
}

func (m *recordingMetrics) Counter(name string, delta int64, tags map[string]string) {
	m.names = append(m.names, name)
	m.tags = append(m.tags, tags)
}
func (m *recordingMetrics) Histogram(name string, value float64, tags map[string]string) {
	m.names = append(m.names, name)
	m.tags = append(m.tags, tags)
}
func (m *recordingMetrics) Gauge(name string, value float64, tags map[string]string) {}

func TestAppMetricsSecondsAndRoute(t *testing.T) {
	table := NewRouteTable()
	table.Route(apientry.RouteArgs{
		Pattern: "/get/:id", Method: "GET",
		Handler: func(req apientry.Request, res apientry.Response) {
			_ = res.SetData("ok").Send()
		},
	})
	if err := table.Builder(); err != nil {
		t.Fatal(err)
	}
	metrics := &recordingMetrics{}
	app, err := New(Options{Table: table, Metrics: metrics})
	if err != nil {
		t.Fatal(err)
	}
	app.Handler().ServeHTTP(httptest.NewRecorder(), httptest.NewRequest("GET", "/en/order/detail/get/7", nil))
	foundSeconds, foundRoute := false, false
	for i, name := range metrics.names {
		if name == "liongo_http_request_duration_seconds" {
			foundSeconds = true
		}
		if metrics.tags[i]["route"] == "/get/:id" {
			foundRoute = true
		}
	}
	if !foundSeconds || !foundRoute {
		t.Fatalf("names = %v, tags = %v", metrics.names, metrics.tags)
	}
}

func TestAppMetrics(t *testing.T) {
	table := NewRouteTable()
	table.Route(apientry.RouteArgs{
		Pattern: "/ping",
		Method:  "GET",
		Handler: func(req apientry.Request, res apientry.Response) {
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
