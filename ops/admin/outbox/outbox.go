// +----------------------------------------------------------------------
// | darkerjoe [ TheNightGaveMeBlackEyes,ButIUseThemToSearchForLight ]
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Author: darkerjoe <xujoehall@gmail.com> | <gzxuchao@163.com>
// +----------------------------------------------------------------------
// | Description: Outbox component adapter for ops/admin
// +----------------------------------------------------------------------
package outbox

import (
	"context"
	"fmt"
	"strings"

	"github.com/darkerjoe/liongo/core"
	"github.com/darkerjoe/liongo/internal/ops"
	"github.com/darkerjoe/liongo/ops/admin"
)

// Options configures an outbox management component.
type Options struct {
	DB        core.Db
	Table     string
	DeadTable string
	Name      string
	// Replay and CountDead can be supplied to adapt other database dialects.
	Replay    func(ctx context.Context, id int64, limit int) (int, error)
	CountDead func(ctx context.Context) (int64, error)
}

// Component adapts an outbox to the generic ops/admin registry.
type Component struct {
	name      string
	table     string
	deadTable string
	replay    func(ctx context.Context, id int64, limit int) (int, error)
	countDead func(ctx context.Context) (int64, error)
}

// New creates an outbox admin component. By default it uses internal ops
// ReplayDead and a dead-letter count query against the configured tables.
func New(opts Options) (*Component, error) {
	if opts.Name == "" {
		opts.Name = "default"
	}
	if opts.Table == "" {
		opts.Table = "ddd_event_outbox"
	}
	if opts.DeadTable == "" {
		opts.DeadTable = "ddd_event_outbox_dead"
	}
	if opts.Replay == nil {
		if opts.DB == nil {
			return nil, fmt.Errorf("outbox: db is required")
		}
		opts.Replay = func(ctx context.Context, id int64, limit int) (int, error) {
			return ops.ReplayDead(ctx, opts.DB, opts.Table, opts.DeadTable, id, limit)
		}
	}
	if opts.CountDead == nil {
		if opts.DB == nil {
			return nil, fmt.Errorf("outbox: db is required")
		}
		opts.CountDead = func(ctx context.Context) (int64, error) {
			query := "SELECT COUNT(*) FROM " + opts.DeadTable
			var count int64
			if err := opts.DB.DB().QueryRowContext(ctx, query).Scan(&count); err != nil {
				return 0, err
			}
			return count, nil
		}
	}
	return &Component{name: opts.Name, table: opts.Table, deadTable: opts.DeadTable, replay: opts.Replay, countDead: opts.CountDead}, nil
}

// Register registers the outbox component and its replay_dead action.
func (c *Component) Register(registry *admin.Registry) error {
	if c == nil || registry == nil {
		return fmt.Errorf("outbox: component or registry is nil")
	}
	if err := registry.RegisterComponent(admin.Component{
		Kind: "outbox", Name: c.name, Description: "Liongo dead-letter outbox administration",
		Health: func(ctx context.Context) admin.Health {
			if _, err := c.countDead(ctx); err != nil {
				return admin.Health{Status: admin.HealthUnhealthy, Checks: []admin.HealthCheck{{Name: "dead_letters", Status: admin.HealthUnhealthy, Message: err.Error()}}}
			}
			return admin.Health{Status: admin.HealthHealthy, Checks: []admin.HealthCheck{{Name: "dead_letters", Status: admin.HealthHealthy}}}
		},
		Status: func(ctx context.Context) (any, error) {
			count, err := c.countDead(ctx)
			if err != nil {
				return nil, err
			}
			return map[string]any{"table": c.table, "dead_table": c.deadTable, "dead_events": count}, nil
		},
	}); err != nil {
		return err
	}
	return registry.RegisterAction(admin.Action{
		ComponentKind: "outbox", ComponentName: c.name, Name: "replay_dead",
		Description: "Move dead-letter events back to the outbox",
		Run: func(ctx context.Context, request admin.ActionRequest) (any, error) {
			id := int64Param(request.Params, "id", 0)
			limit := int(int64Param(request.Params, "limit", 100))
			if limit <= 0 || limit > 10000 {
				return nil, fmt.Errorf("outbox: invalid limit")
			}
			count, err := c.replay(ctx, id, limit)
			if err != nil {
				return nil, err
			}
			return map[string]any{"replayed": count}, nil
		},
	})
}

func int64Param(params map[string]any, key string, fallback int64) int64 {
	value, ok := params[key]
	if !ok {
		return fallback
	}
	switch typed := value.(type) {
	case float64:
		return int64(typed)
	case int:
		return int64(typed)
	case int64:
		return typed
	case string:
		var parsed int64
		if _, err := fmt.Sscan(strings.TrimSpace(typed), &parsed); err == nil {
			return parsed
		}
	}
	return fallback
}
