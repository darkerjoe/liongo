// +----------------------------------------------------------------------
// | darkerjoe [ TheNightGaveMeBlackEyes,ButIUseThemToSearchForLight ]
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Author: darkerjoe <xujoehall@gmail.com> | <gzxuchao@163.com>
// +----------------------------------------------------------------------
// | Description: 单元测试：retention_test.go
// +----------------------------------------------------------------------

package retention

import (
	"context"
	"testing"
	"time"
)

type fakePruner struct {
	calls  int
	before time.Time
}

func (f *fakePruner) PruneAudit(_ context.Context, before time.Time, _ int) (int64, error) {
	f.calls++
	f.before = before
	return 1, nil
}

func TestPrune(t *testing.T) {
	pruner := &fakePruner{}
	now := time.Date(2026, 12, 11, 0, 0, 0, 0, time.UTC)
	policy := Policy{
		Pruner: pruner, RetainFor: 24 * time.Hour, Limit: 10,
		Now: func() time.Time { return now },
	}
	if _, err := policy.Prune(context.Background()); err != nil {
		t.Fatal(err)
	}
	if pruner.calls != 1 || !pruner.before.Equal(now.Add(-24*time.Hour)) {
		t.Fatalf("calls=%d before=%s", pruner.calls, pruner.before)
	}
}

func TestRunCancels(t *testing.T) {
	pruner := &fakePruner{}
	policy := Policy{Pruner: pruner, Interval: 5 * time.Millisecond}
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error, 1)
	go func() { done <- policy.Run(ctx) }()
	time.Sleep(20 * time.Millisecond)
	cancel()
	select {
	case err := <-done:
		if err != nil {
			t.Fatal(err)
		}
	case <-time.After(time.Second):
		t.Fatal("retention did not stop")
	}
	if pruner.calls == 0 {
		t.Fatal("pruner was not called")
	}
}

func TestValidation(t *testing.T) {
	if err := (Policy{}).Run(context.Background()); err == nil {
		t.Fatal("missing pruner should fail")
	}
	if err := (Policy{Pruner: &fakePruner{}}).Run(context.Background()); err == nil {
		t.Fatal("missing interval should fail")
	}
}
