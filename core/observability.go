// +----------------------------------------------------------------------
// | darkerjoe [ TheNightGaveMeBlackEyes,ButIUseThemToSearchForLight ]
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Author: darkerjoe <xujoehall@gmail.com> | <gzxuchao@163.com>
// +----------------------------------------------------------------------
// | Description: 可观测性契约(指标/链路)
// +----------------------------------------------------------------------
package core

import "context"

// Metrics 指标采集接口
// 实现方需保证并发安全; 框架只在请求边界调用
type Metrics interface {
	// Counter 计数器累加
	Counter(name string, delta int64, tags map[string]string)
	// Histogram 直方图(耗时/大小)
	Histogram(name string, value float64, tags map[string]string)
	// Gauge 瞬时值
	Gauge(name string, value float64, tags map[string]string)
}

// MetricsCollector 可选：指标抓取前把运行时统计写入 Metrics。
type MetricsCollector interface {
	CollectMetrics(m Metrics)
}

// Tracer 链路追踪接口
type Tracer interface {
	// Start 开始一个 span, 返回新的 context 与结束函数
	Start(ctx context.Context, name string) (context.Context, func(err error))
}

// NoopMetrics 空实现
type NoopMetrics struct{}

func (NoopMetrics) Counter(name string, delta int64, tags map[string]string)     {}
func (NoopMetrics) Histogram(name string, value float64, tags map[string]string) {}
func (NoopMetrics) Gauge(name string, value float64, tags map[string]string)     {}

// NoopTracer 空实现
type NoopTracer struct{}

func (NoopTracer) Start(ctx context.Context, name string) (context.Context, func(error)) {
	return ctx, func(error) {}
}
