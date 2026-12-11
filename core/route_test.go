package core

import (
	"context"
	"testing"
)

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
