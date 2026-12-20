// +----------------------------------------------------------------------
// | darkerjoe [ TheNightGaveMeBlackEyes,ButIUseThemToSearchForLight ]
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Author: darkerjoe <xujoehall@gmail.com> | <gzxuchao@163.com>
// +----------------------------------------------------------------------
// | Description: Prometheus 指标渲染测试
// +----------------------------------------------------------------------

package prometheus

import (
	"net/http/httptest"
	"strings"
	"sync"
	"testing"

	"github.com/darkerjoe/liongo/v8/core"
)

func TestConcurrentRender(t *testing.T) {
	registry := New()
	var wg sync.WaitGroup
	for i := 0; i < 8; i++ {
		wg.Add(1)
		go func(idx int) {
			defer wg.Done()
			for j := 0; j < 200; j++ {
				registry.Counter("c", 1, map[string]string{"k": "v"})
				registry.Histogram("h", float64(j), nil)
				_ = registry.Render()
			}
		}(i)
	}
	wg.Wait()
}

func TestRegistryRender(t *testing.T) {
	registry := New()
	registry.Counter("http_total", 2, map[string]string{"status": "200"})
	registry.Counter("http_total", 1, map[string]string{"status": "200"})
	registry.Gauge("queue_len", 5, nil)
	registry.Histogram("latency", 0.02, nil)
	registry.Histogram("latency", 0.3, nil)

	out := registry.Render()
	for _, want := range []string{
		`# TYPE http_total counter`,
		`http_total{status="200"} 3`,
		`queue_len 5`,
		`latency_bucket{le="0.025"} 1`,
		`latency_bucket{le="0.5"} 2`,
		`latency_bucket{le="+Inf"} 2`,
		`latency_sum 0.32`,
		`latency_count 2`,
	} {
		if !strings.Contains(out, want) {
			t.Errorf("缺少 %q\n---\n%s", want, out)
		}
	}
}

func TestHandler(t *testing.T) {
	registry := New()
	registry.Counter("c", 1, nil)

	recorder := httptest.NewRecorder()
	registry.Handler().ServeHTTP(recorder, httptest.NewRequest("GET", "/metrics", nil))

	if got := recorder.Header().Get("Content-Type"); !strings.Contains(got, "text/plain") {
		t.Errorf("Content-Type = %q", got)
	}
	if !strings.Contains(recorder.Body.String(), "c 1") {
		t.Errorf("body = %q", recorder.Body.String())
	}
}

type testCollector struct{}

func (testCollector) CollectMetrics(m core.Metrics) {
	m.Gauge("collected", 1, nil)
}

func TestCustomBucketsAndCollector(t *testing.T) {
	registry := NewWithBuckets([]float64{0.1, 1})
	registry.RegisterCollector(testCollector{})
	registry.Histogram("latency", 0.05, nil)
	registry.Histogram("latency", 0.5, nil)
	out := registry.Render()
	for _, want := range []string{
		`latency_bucket{le="0.1"} 1`,
		`latency_bucket{le="1"} 2`,
		`collected 1`,
	} {
		if !strings.Contains(out, want) {
			t.Errorf("missing %q\n%s", want, out)
		}
	}
}

func TestLabelEscaping(t *testing.T) {
	registry := New()
	registry.Counter("c", 1, map[string]string{"path": `a"b\c` + "\n"})
	out := registry.Render()
	if !strings.Contains(out, `path="a\"b\\c\n"`) {
		t.Errorf("转义异常: %s", out)
	}
}
