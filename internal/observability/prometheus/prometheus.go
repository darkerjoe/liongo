// +----------------------------------------------------------------------
// | darkerjoe [ TheNightGaveMeBlackEyes,ButIUseThemToSearchForLight ]
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Author: darkerjoe <xujoehall@gmail.com> | <gzxuchao@163.com>
// +----------------------------------------------------------------------
// | Description: 零依赖 Prometheus 指标实现 + 文本暴露端点
// +----------------------------------------------------------------------
package prometheus

import (
	"fmt"
	"net/http"
	"sort"
	"strconv"
	"strings"
	"sync"

	"github.com/darkerjoe/liongo/v8/core"
)

// defaultBuckets 直方图默认桶(秒/毫秒通用)
var defaultBuckets = []float64{0.005, 0.01, 0.025, 0.05, 0.1, 0.25, 0.5, 1, 2.5, 5, 10}

// sample 单个指标样本
type sample struct {
	kind   string // counter | gauge | histogram
	name   string
	labels map[string]string
	value  float64
	counts []uint64
	sum    float64
	count  uint64
}

// Registry 指标注册表, 实现 core.Metrics
type Registry struct {
	mu         sync.Mutex
	samples    map[string]*sample
	buckets    []float64
	collectors []core.MetricsCollector
}

// New 创建注册表
func New() *Registry {
	return NewWithBuckets(defaultBuckets)
}

// NewWithBuckets 创建使用自定义直方图桶的注册表
func NewWithBuckets(buckets []float64) *Registry {
	if len(buckets) == 0 {
		buckets = defaultBuckets
	}
	copied := append([]float64(nil), buckets...)
	sort.Float64s(copied)
	return &Registry{samples: make(map[string]*sample), buckets: copied}
}

// RegisterCollector 注册抓取前收集器
func (r *Registry) RegisterCollector(collector core.MetricsCollector) {
	if collector == nil {
		return
	}
	r.mu.Lock()
	r.collectors = append(r.collectors, collector)
	r.mu.Unlock()
}

// Counter 计数器累加
func (r *Registry) Counter(name string, delta int64, tags map[string]string) {
	r.mu.Lock()
	defer r.mu.Unlock()
	item := r.get("counter", name, tags)
	item.value += float64(delta)
}

// Gauge 瞬时值
func (r *Registry) Gauge(name string, value float64, tags map[string]string) {
	r.mu.Lock()
	defer r.mu.Unlock()
	item := r.get("gauge", name, tags)
	item.value = value
}

// Histogram 直方图观测
func (r *Registry) Histogram(name string, value float64, tags map[string]string) {
	r.mu.Lock()
	defer r.mu.Unlock()
	item := r.get("histogram", name, tags)
	if item.counts == nil {
		item.counts = make([]uint64, len(r.buckets))
	}
	for i, upper := range r.buckets {
		if value <= upper {
			item.counts[i]++
			break
		}
	}
	item.sum += value
	item.count++
}

// get 取得或创建样本
func (r *Registry) get(kind, name string, tags map[string]string) *sample {
	key := kind + "|" + name + "|" + labelsKey(tags)
	if item, ok := r.samples[key]; ok {
		return item
	}
	// 复制标签, 避免调用方复用/修改同一张 map 造成竞争
	labels := make(map[string]string, len(tags))
	for k, v := range tags {
		labels[k] = v
	}
	item := &sample{kind: kind, name: name, labels: labels}
	r.samples[key] = item
	return item
}

// Handler 返回 /metrics 文本端点
func (r *Registry) Handler() http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		w.Header().Set("Content-Type", "text/plain; version=0.0.4; charset=utf-8")
		_, _ = w.Write([]byte(r.Render()))
	})
}

// Render 生成 Prometheus 文本格式
func (r *Registry) Render() string {
	r.collect()
	r.mu.Lock()
	defer r.mu.Unlock()

	list := make([]*sample, 0, len(r.samples))
	for _, item := range r.samples {
		list = append(list, item)
	}

	sort.Slice(list, func(i, j int) bool {
		if list[i].name != list[j].name {
			return list[i].name < list[j].name
		}
		return labelsKey(list[i].labels) < labelsKey(list[j].labels)
	})

	var builder strings.Builder
	for _, item := range list {
		switch item.kind {
		case "histogram":
			r.renderHistogram(&builder, item)
		default:
			fmt.Fprintf(&builder, "# TYPE %s %s\n", item.name, item.kind)
			fmt.Fprintf(&builder, "%s%s %s\n", item.name, renderLabels(item.labels), formatFloat(item.value))
		}
	}
	return builder.String()
}

func (r *Registry) collect() {
	r.mu.Lock()
	collectors := append([]core.MetricsCollector(nil), r.collectors...)
	r.mu.Unlock()
	for _, collector := range collectors {
		collector.CollectMetrics(r)
	}
}

// renderHistogram 输出直方图(累计桶 + sum + count)
func (r *Registry) renderHistogram(builder *strings.Builder, item *sample) {
	fmt.Fprintf(builder, "# TYPE %s histogram\n", item.name)
	var cumulative uint64
	for i, upper := range r.buckets {
		cumulative += item.counts[i]
		labels := mergeLabels(item.labels, "le", formatFloat(upper))
		fmt.Fprintf(builder, "%s_bucket%s %d\n", item.name, renderLabels(labels), cumulative)
	}
	labels := mergeLabels(item.labels, "le", "+Inf")
	fmt.Fprintf(builder, "%s_bucket%s %d\n", item.name, renderLabels(labels), item.count)
	fmt.Fprintf(builder, "%s_sum%s %s\n", item.name, renderLabels(item.labels), formatFloat(item.sum))
	fmt.Fprintf(builder, "%s_count%s %d\n", item.name, renderLabels(item.labels), item.count)
}

// labelsKey 生成标签排序键
func labelsKey(tags map[string]string) string {
	if len(tags) == 0 {
		return ""
	}
	keys := make([]string, 0, len(tags))
	for key := range tags {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	var builder strings.Builder
	for _, key := range keys {
		builder.WriteString(key)
		builder.WriteByte('=')
		builder.WriteString(tags[key])
		builder.WriteByte(',')
	}
	return builder.String()
}

// renderLabels 输出 {k="v",...}
func renderLabels(tags map[string]string) string {
	if len(tags) == 0 {
		return ""
	}
	keys := make([]string, 0, len(tags))
	for key := range tags {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	var builder strings.Builder
	builder.WriteByte('{')
	for i, key := range keys {
		if i > 0 {
			builder.WriteByte(',')
		}
		builder.WriteString(key)
		builder.WriteString(`="`)
		builder.WriteString(escape(tags[key]))
		builder.WriteByte('"')
	}
	builder.WriteByte('}')
	return builder.String()
}

// mergeLabels 复制并追加一个标签
func mergeLabels(tags map[string]string, key, value string) map[string]string {
	merged := make(map[string]string, len(tags)+1)
	for k, v := range tags {
		merged[k] = v
	}
	merged[key] = value
	return merged
}

// escape 转义标签值
func escape(value string) string {
	value = strings.ReplaceAll(value, `\`, `\\`)
	value = strings.ReplaceAll(value, `"`, `\"`)
	value = strings.ReplaceAll(value, "\n", `\n`)
	return value
}

// formatFloat 格式化数值
func formatFloat(value float64) string {
	return strconv.FormatFloat(value, 'g', -1, 64)
}

var _ core.Metrics = (*Registry)(nil)
