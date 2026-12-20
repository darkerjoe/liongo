// +----------------------------------------------------------------------
// | darkerjoe [ TheNightGaveMeBlackEyes,ButIUseThemToSearchForLight ]
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Author: darkerjoe <xujoehall@gmail.com> | <gzxuchao@163.com>
// +----------------------------------------------------------------------
// | Description: 单元测试：entry_conformance_test.go
// +----------------------------------------------------------------------

package liongo

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/darkerjoe/liongo/v8/core"
	"github.com/darkerjoe/liongo/v8/internal/entry/api"
	"github.com/darkerjoe/liongo/v8/internal/entry/cli"
	entrygrpc "github.com/darkerjoe/liongo/v8/internal/entry/grpc"
	"github.com/darkerjoe/liongo/v8/internal/entry/mq"
)

func TestEntryBindings(t *testing.T) {
	app, err := New(Options{
		APIUseRoute: true,
		Bindings: []core.Binding{
			{Protocol: "http", Operation: "GET", Target: "/ping", Action: "ping"},
			{Protocol: "cli", Target: "ping", Action: "ping"},
			{Protocol: "grpc", Operation: "/demo.Demo/Ping", Target: "/demo.Demo/Ping", Action: "ping"},
			{Protocol: "mq", Operation: "ping", Target: "ping", Action: "ping"},
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	defer app.Close()
	if err := app.RegisterAction("ping", func(context.Context, core.Invocation) (core.Reply, error) {
		return core.Reply{Code: "ok"}, nil
	}); err != nil {
		t.Fatal(err)
	}

	httpRequest, err := (api.Requester{}).Project(context.Background(), httptest.NewRequest(http.MethodGet, "/ping", nil))
	if err != nil {
		t.Fatal(err)
	}
	cliRequest, err := (cli.Requester{}).Project(context.Background(), []string{"ping"})
	if err != nil {
		t.Fatal(err)
	}
	grpcRequest, err := (entrygrpc.Requester{}).Project(context.Background(), entrygrpc.Request{Method: "/demo.Demo/Ping"})
	if err != nil {
		t.Fatal(err)
	}
	mqRequest, err := (mq.Requester{}).Project(context.Background(), mq.Message{Topic: "ping", Action: "ping"})
	if err != nil {
		t.Fatal(err)
	}
	for _, request := range []core.RouteRequest{httpRequest, cliRequest, grpcRequest, mqRequest} {
		reply, err := app.DispatchRoute(context.Background(), request)
		if err != nil {
			t.Fatalf("%s: %v", request.Protocol, err)
		}
		if reply.Code != "ok" {
			t.Fatalf("%s reply=%+v", request.Protocol, reply)
		}
	}
}
