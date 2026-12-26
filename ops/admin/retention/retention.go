// +----------------------------------------------------------------------
// | darkerjoe [ TheNightGaveMeBlackEyes,ButIUseThemToSearchForLight ]
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Author: darkerjoe <xujoehall@gmail.com> | <gzxuchao@163.com>
// +----------------------------------------------------------------------
// | Description: Authz retention component adapter for ops/admin
// +----------------------------------------------------------------------
package retention

import (
	"context"
	"fmt"
	"sync"
	"time"

	"github.com/darkerjoe/liongo/core"
	authzretention "github.com/darkerjoe/liongo/internal/authz/retention"
	"github.com/darkerjoe/liongo/ops/admin"
)

// Options configures an authz retention management component.
type Options struct {
	Pruner    core.AuditPruner
	Interval  time.Duration
	RetainFor time.Duration
	Limit     int
	Now       func() time.Time
}

// Component owns one retention policy and exposes it through ops/admin.
type Component struct {
	policy *authzretention.Policy

	mu        sync.RWMutex
	lastRun   time.Time
	lastPrune int64
	lastError string
}

// New creates an authz retention component.
func New(opts Options) (*Component, error) {
	if opts.Pruner == nil {
		return nil, fmt.Errorf("retention: pruner is required")
	}
	if opts.Interval <= 0 {
		return nil, fmt.Errorf("retention: interval must be positive")
	}
	if opts.RetainFor < 0 {
		return nil, fmt.Errorf("retention: retain duration cannot be negative")
	}
	policy := &authzretention.Policy{
		Pruner: opts.Pruner, Interval: opts.Interval, RetainFor: opts.RetainFor,
		Limit: opts.Limit, Now: opts.Now,
	}
	component := &Component{policy: policy}
	policy.Observer = func(_ context.Context, result authzretention.RunResult) {
		component.mu.Lock()
		component.lastRun = result.FinishedAt
		component.lastPrune = result.Pruned
		if result.Err != nil {
			component.lastError = result.Err.Error()
		} else {
			component.lastError = ""
		}
		component.mu.Unlock()
	}
	return component, nil
}

// Run starts the periodic retention task until the context is cancelled.
func (c *Component) Run(ctx context.Context) error {
	if c == nil {
		return fmt.Errorf("retention: component is nil")
	}
	return c.policy.Run(ctx)
}

// Register registers the retention component and its prune action.
func (c *Component) Register(registry *admin.Registry) error {
	if c == nil || registry == nil {
		return fmt.Errorf("retention: component or registry is nil")
	}
	if err := registry.RegisterComponent(admin.Component{
		Kind: "retention", Name: "authz", Description: "Authz audit retention task",
		Health: func(context.Context) admin.Health {
			c.mu.RLock()
			defer c.mu.RUnlock()
			if c.lastError != "" {
				return admin.Health{Status: admin.HealthUnhealthy, Checks: []admin.HealthCheck{{Name: "last_prune", Status: admin.HealthUnhealthy, Message: c.lastError}}}
			}
			return admin.Health{Status: admin.HealthHealthy, Checks: []admin.HealthCheck{{Name: "last_prune", Status: admin.HealthHealthy}}}
		},
		Status: func(context.Context) (any, error) {
			c.mu.RLock()
			defer c.mu.RUnlock()
			return map[string]any{
				"interval": c.policy.Interval.String(), "retain_for": c.policy.RetainFor.String(),
				"limit": c.policy.Limit, "last_run_at": c.lastRun, "last_pruned": c.lastPrune,
				"last_error": c.lastError,
			}, nil
		},
	}); err != nil {
		return err
	}
	return registry.RegisterAction(admin.Action{
		ComponentKind: "retention", ComponentName: "authz", Name: "prune",
		Description: "Execute the authz audit retention pass now",
		Run: func(ctx context.Context, _ admin.ActionRequest) (any, error) {
			count, err := c.policy.Prune(ctx)
			if err != nil {
				return nil, err
			}
			return map[string]any{"pruned": count}, nil
		},
	})
}
