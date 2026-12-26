// +----------------------------------------------------------------------
// | darkerjoe [ TheNightGaveMeBlackEyes,ButIUseThemToSearchForLight ]
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Author: darkerjoe <xujoehall@gmail.com> | <gzxuchao@163.com>
// +----------------------------------------------------------------------
// | Description: Notifier queue read-only component adapter for ops/admin
// +----------------------------------------------------------------------
package notifier

import (
	"context"
	"fmt"

	"github.com/darkerjoe/liongo/ops/admin"
)

// Snapshot is the standard read-only view of a notifier queue.
type Snapshot struct {
	Enqueued int64 `json:"enqueued"`
	Sent     int64 `json:"sent"`
	Failed   int64 `json:"failed"`
	Dropped  int64 `json:"dropped"`
	Pending  int   `json:"pending"`
	Closed   bool  `json:"closed,omitempty"`
}

// Options configures a notifier queue component.
type Options struct {
	Name    string
	Channel string
	Stats   func() Snapshot
}

// Register adds a read-only notifier component to the admin registry.
func Register(registry *admin.Registry, opts Options) error {
	if registry == nil {
		return fmt.Errorf("notifier: registry is nil")
	}
	if opts.Name == "" {
		opts.Name = "default"
	}
	if opts.Stats == nil {
		return fmt.Errorf("notifier: stats function is required")
	}
	return registry.RegisterComponent(admin.Component{
		Kind: "notifier", Name: opts.Name, Description: "Notifier delivery queue",
		Health: func(context.Context) admin.Health {
			snapshot := opts.Stats()
			if snapshot.Closed {
				return admin.Health{Status: admin.HealthUnhealthy, Checks: []admin.HealthCheck{{Name: "queue", Status: admin.HealthUnhealthy, Message: "queue is closed"}}}
			}
			return admin.Health{Status: admin.HealthHealthy, Checks: []admin.HealthCheck{{Name: "queue", Status: admin.HealthHealthy}}}
		},
		Status: func(context.Context) (any, error) {
			return map[string]any{"channel": opts.Channel, "stats": opts.Stats()}, nil
		},
	})
}
