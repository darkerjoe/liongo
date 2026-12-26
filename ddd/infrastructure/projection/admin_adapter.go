// +----------------------------------------------------------------------
// | darkerjoe [ TheNightGaveMeBlackEyes,ButIUseThemToSearchForLight ]
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Author: darkerjoe <xujoehall@gmail.com> | <gzxuchao@163.com>
// +----------------------------------------------------------------------
// | Description: Projection adapter for generic ops/admin registry
// +----------------------------------------------------------------------
package projection

import (
	"context"
	"fmt"

	"github.com/darkerjoe/liongo/ops/admin"
)

// RegisterAdmin registers every configured projector and its rebuild, replay
// and clear_failures actions in a generic ops/admin registry. The worker must
// be running for actions to execute; use WorkerOptions.DisableHTTP when the
// generic handler is mounted separately.
func (w *Worker) RegisterAdmin(registry *admin.Registry) error {
	if w == nil {
		return fmt.Errorf("projection: worker is nil")
	}
	if registry == nil {
		return fmt.Errorf("projection: admin registry is nil")
	}
	for _, projector := range w.runner.projectors {
		name := projector.name
		if err := registry.RegisterComponent(admin.Component{
			Kind: "projection", Name: name, Description: "Liongo projection runtime",
			Health: func(ctx context.Context) admin.Health {
				status, err := w.projectorStatus(ctx, name)
				if err != nil {
					return admin.Health{Status: admin.HealthUnhealthy, Checks: []admin.HealthCheck{{Name: "status", Status: admin.HealthUnhealthy, Message: err.Error()}}}
				}
				statusText := admin.HealthHealthy
				message := ""
				if status.LastError != "" || status.Failures > 0 {
					statusText = admin.HealthUnhealthy
					message = status.LastError
					if message == "" {
						message = fmt.Sprintf("%d projection failures", status.Failures)
					}
				}
				return admin.Health{Status: statusText, Checks: []admin.HealthCheck{{Name: "projection", Status: statusText, Message: message}}}
			},
			Status: func(ctx context.Context) (any, error) {
				return w.projectorStatus(ctx, name)
			},
		}); err != nil {
			return err
		}
		actions := []admin.Action{
			{
				ComponentKind: "projection", ComponentName: name, Name: "rebuild",
				Description: "Clear and rebuild the projection read model",
				Run: func(ctx context.Context, _ admin.ActionRequest) (any, error) {
					return map[string]any{"projection": name}, w.Rebuild(ctx, name)
				},
			},
			{
				ComponentKind: "projection", ComponentName: name, Name: "replay",
				Description: "Rewind the checkpoint to the first recorded failure",
				Run: func(ctx context.Context, _ admin.ActionRequest) (any, error) {
					return map[string]any{"projection": name}, w.Replay(ctx, name)
				},
			},
			{
				ComponentKind: "projection", ComponentName: name, Name: "clear_failures",
				Description: "Clear recorded projection failures",
				Run: func(ctx context.Context, _ admin.ActionRequest) (any, error) {
					return map[string]any{"projection": name}, w.ClearFailures(ctx, name)
				},
			},
		}
		for _, action := range actions {
			if err := registry.RegisterAction(action); err != nil {
				return err
			}
		}
	}
	return nil
}

func (w *Worker) projectorStatus(ctx context.Context, name string) (Status, error) {
	statuses, err := w.runner.Status(ctx)
	if err != nil {
		return Status{}, err
	}
	for _, status := range statuses {
		if status.Name == name {
			return status, nil
		}
	}
	return Status{}, fmt.Errorf("%w: %s", ErrUnknownProjection, name)
}
