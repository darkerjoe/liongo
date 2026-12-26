// +----------------------------------------------------------------------
// | darkerjoe [ TheNightGaveMeBlackEyes,ButIUseThemToSearchForLight ]
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Author: darkerjoe <xujoehall@gmail.com> | <gzxuchao@163.com>
// +----------------------------------------------------------------------
// | Description: In-memory checkpoint and lease tests
// +----------------------------------------------------------------------
package projection

import (
	"context"
	"errors"
	"testing"
	"time"
)

func TestMemoryCheckpointsAndLease(t *testing.T) {
	ctx := context.Background()
	store := NewMemoryCheckpoints()
	if pos, err := store.Load(ctx, "p"); err != nil || pos != 0 {
		t.Fatalf("initial position=%d err=%v", pos, err)
	}
	if err := store.Save(ctx, nil, "p", 3, ""); err != nil {
		t.Fatal(err)
	}
	if err := store.Save(ctx, nil, "p", 2, ""); err != nil {
		t.Fatal(err)
	}
	if pos, _ := store.Load(ctx, "p"); pos != 3 {
		t.Fatalf("position=%d, want 3", pos)
	}
	if err := store.Reset(ctx, "p"); err != nil {
		t.Fatal(err)
	}
	if pos, _ := store.Load(ctx, "p"); pos != 0 {
		t.Fatalf("position=%d, want 0", pos)
	}

	claimed, err := store.Claim(ctx, "p", "owner-a", time.Minute)
	if err != nil || !claimed {
		t.Fatalf("claim=%v err=%v", claimed, err)
	}
	if claimed, _ := store.Claim(ctx, "p", "owner-b", time.Minute); claimed {
		t.Fatal("second owner should not claim an active lease")
	}
	if err := store.Save(ctx, nil, "p", 1, "owner-b"); !errors.Is(err, ErrLeaseLost) {
		t.Fatalf("save with wrong owner=%v", err)
	}
	if err := store.Save(ctx, nil, "p", 1, "owner-a"); err != nil {
		t.Fatal(err)
	}
	if err := store.Release(ctx, "p", "owner-a"); err != nil {
		t.Fatal(err)
	}
	if claimed, _ := store.Claim(ctx, "p", "owner-b", time.Minute); !claimed {
		t.Fatal("owner-b should claim after release")
	}
}
