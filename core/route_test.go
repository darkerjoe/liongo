// +----------------------------------------------------------------------
// | darkerjoe [ TheNightGaveMeBlackEyes,ButIUseThemToSearchForLight ]
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Author: darkerjoe <xujoehall@gmail.com> | <gzxuchao@163.com>
// +----------------------------------------------------------------------
// | Description: 单元测试：route_test.go
// +----------------------------------------------------------------------

package core

import (
	"context"
	"testing"
)

func TestBindingKeyOrderInsensitive(t *testing.T) {
	a := &RouteSpec{RouteName: "a", ActionName: "a", Protocols: []string{"http", "cli"}, Operations: []string{"GET", "POST"}}
	b := &RouteSpec{RouteName: "b", ActionName: "b", Protocols: []string{"cli", "http"}, Operations: []string{"POST", "GET"}}
	if a.BindingKey() != b.BindingKey() {
		t.Fatalf("keys differ: %q vs %q", a.BindingKey(), b.BindingKey())
	}
}

func TestRouteSpecRestWildcard(t *testing.T) {
	route := &RouteSpec{RouteName: "files", ActionName: "files", Target: "/files/**"}
	match, ok, err := route.Match(context.Background(), RouteRequest{Target: "/files/a/b/c"})
	if err != nil || !ok {
		t.Fatalf("ok=%v err=%v", ok, err)
	}
	if match.Params["**"] != "a/b/c" {
		t.Fatalf("params=%v", match.Params)
	}
}

func TestRouteSpecRegexDefaultsAppend(t *testing.T) {
	route := &RouteSpec{
		RouteName: "task", ActionName: "task",
		Target:   "/task/{id}",
		Regex:    map[string]string{"id": `^\d+$`},
		Defaults: map[string]string{"page": "1"},
		Append:   map[string]string{"sort": "desc"},
	}
	match, ok, err := route.Match(context.Background(), RouteRequest{Target: "/task/42"})
	if err != nil || !ok {
		t.Fatalf("ok=%v err=%v", ok, err)
	}
	if match.Params["page"] != "1" || match.Params["sort"] != "desc" {
		t.Fatalf("params=%v", match.Params)
	}
	if _, ok, err := route.Match(context.Background(), RouteRequest{Target: "/task/x"}); err != nil || ok {
		t.Fatalf("regex should reject: ok=%v err=%v", ok, err)
	}
}
