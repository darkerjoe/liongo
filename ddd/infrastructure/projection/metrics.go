// +----------------------------------------------------------------------
// | darkerjoe [ TheNightGaveMeBlackEyes,ButIUseThemToSearchForLight ]
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Author: darkerjoe <xujoehall@gmail.com> | <gzxuchao@163.com>
// +----------------------------------------------------------------------
// | Description: Projection lag/failure operational metrics
// +----------------------------------------------------------------------
package projection

import "context"

// ReportMetrics publishes lag, failure count, checkpoint and health gauges.
// It is best-effort when called by Run; callers can also call it from a
// background metrics reporter.
func (p *Projector) ReportMetrics(ctx context.Context) error {
	if p == nil || p.metrics == nil {
		return nil
	}
	status, err := p.Status(ctx)
	if err != nil {
		return err
	}
	tags := map[string]string{"projection": p.name}
	p.metrics.Gauge("liongo_projection_checkpoint_position", float64(status.Checkpoint), tags)
	p.metrics.Gauge("liongo_projection_latest_position", float64(status.LatestPosition), tags)
	p.metrics.Gauge("liongo_projection_lag", float64(status.Lag), tags)
	p.metrics.Gauge("liongo_projection_failures", float64(status.Failures), tags)
	running := 0.0
	if status.Running {
		running = 1
	}
	p.metrics.Gauge("liongo_projection_running", running, tags)
	healthy := 0.0
	if status.LastError == "" && status.Failures == 0 {
		healthy = 1
	}
	p.metrics.Gauge("liongo_projection_healthy", healthy, tags)
	return nil
}
