// +----------------------------------------------------------------------
// | darkerjoe [ TheNightGaveMeBlackEyes,ButIUseThemToSearchForLight ]
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Author: darkerjoe <xujoehall@gmail.com> | <gzxuchao@163.com>
// +----------------------------------------------------------------------
// | Description: Query registry and typed dispatch edge tests
// +----------------------------------------------------------------------
package query

import (
	"context"
	"testing"
)

type edgeQuery struct{ name string }

func (q edgeQuery) QueryName() string { return q.name }

func TestQueryDispatcherAndTypedEdges(t *testing.T) {
	var nilDispatcher *Dispatcher
	if err := nilDispatcher.Register("x", HandlerFunc(func(context.Context, Query) (any, error) { return nil, nil })); err == nil {
		t.Fatal("nil dispatcher register should fail")
	}
	if _, err := nilDispatcher.Dispatch(context.Background(), edgeQuery{name: "x"}); err == nil {
		t.Fatal("nil dispatcher dispatch should fail")
	}
	dispatcher := NewDispatcher()
	handler := HandlerFunc(func(context.Context, Query) (any, error) { return nil, nil })
	if err := dispatcher.Register("", handler); err == nil {
		t.Fatal("empty query name should fail")
	}
	if err := dispatcher.Register("x", nil); err == nil {
		t.Fatal("nil query handler should fail")
	}
	if err := dispatcher.Register("x", handler); err != nil {
		t.Fatal(err)
	}
	if err := dispatcher.Register("x", handler); err == nil {
		t.Fatal("duplicate query handler should fail")
	}
	if _, err := dispatcher.Dispatch(context.Background(), nil); err == nil {
		t.Fatal("nil query should fail")
	}
	if _, err := dispatcher.Dispatch(context.Background(), edgeQuery{name: ""}); err == nil {
		t.Fatal("empty query name dispatch should fail")
	}
	if _, err := dispatcher.Dispatch(context.Background(), edgeQuery{name: "missing"}); err == nil {
		t.Fatal("unknown query should fail")
	}
	typed := QueryHandler[edgeQuery](func(context.Context, edgeQuery) (int, error) { return 7, nil })
	if _, err := typed.Handle(context.Background(), otherQuery{}); err == nil {
		t.Fatal("typed query handler type mismatch should fail")
	}

	if err := dispatcher.Register("typed.nil", HandlerFunc(func(context.Context, Query) (any, error) {
		return nil, nil
	})); err != nil {
		t.Fatal(err)
	}
	if result, err := DispatchTyped[edgeQuery, int](context.Background(), dispatcher, edgeQuery{name: "typed.nil"}); err != nil || result != 0 {
		t.Fatalf("typed nil result=%d err=%v", result, err)
	}
	if err := dispatcher.Register("typed.bad", HandlerFunc(func(context.Context, Query) (any, error) {
		return "text", nil
	})); err != nil {
		t.Fatal(err)
	}
	if _, err := DispatchTyped[edgeQuery, int](context.Background(), dispatcher, edgeQuery{name: "typed.bad"}); err == nil {
		t.Fatal("typed result mismatch should fail")
	}
	if err := RegisterTyped[edgeQuery, int](dispatcher, "typed.ok", func(context.Context, edgeQuery) (int, error) { return 9, nil }); err != nil {
		t.Fatal(err)
	}
	if result, err := DispatchTyped[edgeQuery, int](context.Background(), dispatcher, edgeQuery{name: "typed.ok"}); err != nil || result != 9 {
		t.Fatalf("typed success result=%d err=%v", result, err)
	}
}
