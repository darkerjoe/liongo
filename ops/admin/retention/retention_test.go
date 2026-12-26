// +----------------------------------------------------------------------
// | darkerjoe [ TheNightGaveMeBlackEyes,ButIUseThemToSearchForLight ]
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Author: darkerjoe <xujoehall@gmail.com> | <gzxuchao@163.com>
// +----------------------------------------------------------------------
// | Description: Authz retention admin component tests
// +----------------------------------------------------------------------
package retention

import (
	"context"
	"testing"
	"time"

	"github.com/darkerjoe/liongo/ops/admin"
)

type fakePruner struct{ count int64 }

func (p fakePruner) PruneAudit(context.Context, time.Time, int) (int64, error) {
	return p.count, nil
}

func TestRetentionComponent(t *testing.T) {
	component, err := New(Options{Pruner: fakePruner{count: 3}, Interval: time.Minute, RetainFor: time.Hour})
	if err != nil {
		t.Fatal(err)
	}
	registry := admin.NewRegistry()
	if err := component.Register(registry); err != nil {
		t.Fatal(err)
	}
	if _, err := component.policy.Prune(context.Background()); err != nil {
		t.Fatal(err)
	}
	component.mu.RLock()
	defer component.mu.RUnlock()
	if component.lastPrune != 3 {
		t.Fatalf("lastPrune=%d", component.lastPrune)
	}
}
