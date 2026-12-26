// +----------------------------------------------------------------------
// | darkerjoe [ TheNightGaveMeBlackEyes,ButIUseThemToSearchForLight ]
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Author: darkerjoe <xujoehall@gmail.com> | <gzxuchao@163.com>
// +----------------------------------------------------------------------
// | Description: In-memory projection failure tests
// +----------------------------------------------------------------------
package projection

import (
	"context"
	"testing"
)

func TestMemoryFailures(t *testing.T) {
	ctx := context.Background()
	store := NewMemoryFailures()
	failure := Failure{Projection: "p", Position: 3, EventID: "e3", Attempts: 2, Error: "boom"}
	if err := store.Record(ctx, nil, failure); err != nil {
		t.Fatal(err)
	}
	list, err := store.List(ctx, "p", 10)
	if err != nil || len(list) != 1 || list[0].FailedAt.IsZero() {
		t.Fatalf("list=%+v err=%v", list, err)
	}
	if err := store.Record(ctx, nil, Failure{Projection: "p", Position: 3, EventID: "e3", Attempts: 3, Error: "again"}); err != nil {
		t.Fatal(err)
	}
	list, _ = store.List(ctx, "p", 10)
	if len(list) != 1 || list[0].Attempts != 3 {
		t.Fatalf("updated list=%+v", list)
	}
	if err := store.Clear(ctx, "p", 3); err != nil {
		t.Fatal(err)
	}
	if list, _ := store.List(ctx, "p", 10); len(list) != 0 {
		t.Fatalf("after clear list=%+v", list)
	}
}
