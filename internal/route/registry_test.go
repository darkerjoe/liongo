// +----------------------------------------------------------------------
// | darkerjoe [ TheNightGaveMeBlackEyes,ButIUseThemToSearchForLight ]
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Author: darkerjoe <xujoehall@gmail.com> | <gzxuchao@163.com>
// +----------------------------------------------------------------------
// | Description: 单元测试：registry_test.go
// +----------------------------------------------------------------------

package route

import (
	"context"
	"testing"

	"github.com/darkerjoe/liongo/v8/core"
)

func TestRegistryMatch(t *testing.T) {
	registry := New()
	if err := registry.Register(&core.RouteSpec{
		RouteName: "task.read", ActionName: "task.read",
		Protocols: []string{"http"}, Operations: []string{"GET"},
		Target: "/task/{id}",
	}); err != nil {
		t.Fatal(err)
	}
	match, ok, err := registry.Match(context.Background(), core.RouteRequest{
		Protocol: "http", Operation: "GET", Target: "/task/1",
	})
	if err != nil || !ok {
		t.Fatalf("match=%v ok=%v err=%v", match, ok, err)
	}
	if match.Params["id"] != "1" {
		t.Fatalf("params=%v", match.Params)
	}
	if _, ok, err := registry.Match(context.Background(), core.RouteRequest{
		Protocol: "grpc", Operation: "GET", Target: "/task/1",
	}); err == nil || ok {
		t.Fatalf("expected not found: ok=%v err=%v", ok, err)
	}
}

type customRoute struct{}

func (customRoute) Name() string   { return "custom" }
func (customRoute) Action() string { return "custom" }
func (customRoute) Guards() []core.Guard {
	return nil
}
func (customRoute) Match(context.Context, core.RouteRequest) (core.RouteMatch, bool, error) {
	return core.RouteMatch{Route: customRoute{}}, true, nil
}

func TestCustomRouteWithoutProtocolIndex(t *testing.T) {
	registry := New()
	if err := registry.Register(customRoute{}); err != nil {
		t.Fatal(err)
	}
	match, ok, err := registry.Match(context.Background(), core.RouteRequest{Protocol: "http"})
	if err != nil || !ok || match.Route.Name() != "custom" {
		t.Fatalf("match=%v ok=%v err=%v", match, ok, err)
	}
}

func TestWildcardPriority(t *testing.T) {
	registry := New()
	if err := registry.Register(&core.RouteSpec{
		RouteName: "http", ActionName: "http", Protocols: []string{"http"},
		Target: "/x", RoutePriority: 1,
	}); err != nil {
		t.Fatal(err)
	}
	if err := registry.Register(&core.RouteSpec{
		RouteName: "wild", ActionName: "wild", Target: "/x", RoutePriority: 10,
	}); err != nil {
		t.Fatal(err)
	}
	match, ok, err := registry.Match(context.Background(), core.RouteRequest{
		Protocol: "http", Target: "/x",
	})
	if err != nil || !ok {
		t.Fatalf("ok=%v err=%v", ok, err)
	}
	if match.Route.Name() != "wild" {
		t.Fatalf("route=%s", match.Route.Name())
	}
}

func TestRegistryConflict(t *testing.T) {
	registry := New()
	if err := registry.Register(&core.RouteSpec{
		RouteName: "a", ActionName: "a",
		Protocols: []string{"http"}, Operations: []string{"GET"}, Target: "/task",
	}); err != nil {
		t.Fatal(err)
	}
	if err := registry.Register(&core.RouteSpec{
		RouteName: "same-priority", ActionName: "same-priority",
		Protocols: []string{"http"}, Operations: []string{"GET"}, Target: "/task",
	}); err == nil {
		t.Fatal("same priority conflict should fail")
	}
	if err := registry.Register(&core.RouteSpec{
		RouteName: "higher", ActionName: "higher", RoutePriority: 10,
		Protocols: []string{"http"}, Operations: []string{"GET"}, Target: "/task",
	}); err != nil {
		t.Fatalf("higher priority should be allowed: %v", err)
	}
}

func TestRegistryPriority(t *testing.T) {
	registry := New()
	for _, route := range []*core.RouteSpec{
		{RouteName: "low", ActionName: "low", RoutePriority: 1},
		{RouteName: "high", ActionName: "high", RoutePriority: 10},
	} {
		if err := registry.Register(route); err != nil {
			t.Fatal(err)
		}
	}
	match, ok, err := registry.Match(context.Background(), core.RouteRequest{})
	if err != nil || !ok {
		t.Fatalf("ok=%v err=%v", ok, err)
	}
	if match.Route.Name() != "high" {
		t.Fatalf("route=%s", match.Route.Name())
	}
}

func TestRegistryDuplicate(t *testing.T) {
	registry := New()
	route := &core.RouteSpec{RouteName: "a", ActionName: "a"}
	if err := registry.Register(route); err != nil {
		t.Fatal(err)
	}
	if err := registry.Register(route); err == nil {
		t.Fatal("duplicate route should fail")
	}
}
