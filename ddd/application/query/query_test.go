// +----------------------------------------------------------------------
// | darkerjoe [ TheNightGaveMeBlackEyes,ButIUseThemToSearchForLight ]
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Author: darkerjoe <xujoehall@gmail.com> | <gzxuchao@163.com>
// +----------------------------------------------------------------------
// | Description: Query dispatcher tests
// +----------------------------------------------------------------------
package query

import (
	"context"
	"errors"
	"testing"
)

type testQuery struct{ value string }

func (q testQuery) QueryName() string { return "test.query" }

func TestTypedQueryHelpers(t *testing.T) {
	dispatcher := NewDispatcher()
	if err := RegisterTyped(dispatcher, "test.query", func(_ context.Context, q testQuery) (string, error) {
		return q.value, nil
	}); err != nil {
		t.Fatal(err)
	}
	result, err := DispatchTyped[testQuery, string](context.Background(), dispatcher, testQuery{value: "typed"})
	if err != nil || result != "typed" {
		t.Fatalf("result=%q err=%v", result, err)
	}
	if err := RegisterTyped(dispatcher, "test.query", func(context.Context, testQuery) (string, error) { return "", nil }); !errors.Is(err, ErrDuplicateHandler) {
		t.Fatalf("duplicate err=%v", err)
	}
}

type otherQuery struct{}

func (otherQuery) QueryName() string { return "other.query" }

func TestDispatcherDispatchAndMiddleware(t *testing.T) {
	var order []string
	dispatcher := NewDispatcher(func(next Handler) Handler {
		return HandlerFunc(func(ctx context.Context, q Query) (any, error) {
			order = append(order, "outer-before")
			result, err := next.Handle(ctx, q)
			order = append(order, "outer-after")
			return result, err
		})
	})
	if err := dispatcher.Register("test.query", HandlerFunc(func(_ context.Context, q Query) (any, error) {
		order = append(order, "handler:"+q.(testQuery).value)
		return "ok", nil
	})); err != nil {
		t.Fatal(err)
	}
	result, err := dispatcher.Dispatch(context.Background(), testQuery{value: "x"})
	if err != nil || result != "ok" {
		t.Fatalf("result=%v err=%v", result, err)
	}
	want := []string{"outer-before", "handler:x", "outer-after"}
	if len(order) != len(want) {
		t.Fatalf("order=%v", order)
	}
	for i := range want {
		if order[i] != want[i] {
			t.Fatalf("order=%v want=%v", order, want)
		}
	}
}

func TestDispatcherErrors(t *testing.T) {
	dispatcher := NewDispatcher()
	if err := dispatcher.Register("test.query", nil); !errors.Is(err, ErrInvalidQuery) {
		t.Fatalf("nil handler err=%v", err)
	}
	if err := dispatcher.Register("test.query", HandlerFunc(func(context.Context, Query) (any, error) { return nil, nil })); err != nil {
		t.Fatal(err)
	}
	if err := dispatcher.Register("test.query", HandlerFunc(func(context.Context, Query) (any, error) { return nil, nil })); !errors.Is(err, ErrDuplicateHandler) {
		t.Fatalf("duplicate err=%v", err)
	}
	if _, err := dispatcher.Dispatch(context.Background(), nil); !errors.Is(err, ErrInvalidQuery) {
		t.Fatalf("nil query err=%v", err)
	}
	if _, err := dispatcher.Dispatch(context.Background(), otherQuery{}); !errors.Is(err, ErrUnknownQuery) {
		t.Fatalf("unknown err=%v", err)
	}
}
