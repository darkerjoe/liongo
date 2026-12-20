// +----------------------------------------------------------------------
// | darkerjoe [ TheNightGaveMeBlackEyes,ButIUseThemToSearchForLight ]
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Author: darkerjoe <xujoehall@gmail.com> | <gzxuchao@163.com>
// +----------------------------------------------------------------------
// | Description: 程序入口：dev/examples/grpc-entry
// +----------------------------------------------------------------------

package main

import (
	"context"
	"log"
	"os"
	"os/signal"

	liongo "github.com/darkerjoe/liongo/v8"
	"github.com/darkerjoe/liongo/v8/core"
	entrygrpc "github.com/darkerjoe/liongo/v8/internal/entry/grpc"
	"google.golang.org/grpc"
	"google.golang.org/protobuf/types/known/emptypb"
)

type demoService interface{}

func main() {
	app, err := liongo.New(liongo.Options{
		APIUseRoute: true,
		Bindings: []core.Binding{
			{Protocol: "grpc", Operation: "/demo.Demo/Ping", Target: "/demo.Demo/Ping", Action: "ping"},
		},
		Entries: map[string]map[string]any{
			"grpc": {
				"addr":     ":9090",
				"register": register,
			},
		},
	})
	if err != nil {
		log.Fatal(err)
	}
	defer app.Close()

	if err := app.RegisterAction("ping", func(context.Context, core.Invocation) (core.Reply, error) {
		return core.Reply{Data: map[string]any{"message": "pong"}}, nil
	}); err != nil {
		log.Fatal(err)
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()
	log.Println("gRPC /demo.Demo/Ping on :9090")
	if err := app.Entry("grpc").Run(ctx); err != nil {
		log.Fatal(err)
	}
}

func register(server *grpc.Server, dispatcher core.Dispatcher) {
	server.RegisterService(&grpc.ServiceDesc{
		ServiceName: "demo.Demo",
		HandlerType: (*demoService)(nil),
		Methods: []grpc.MethodDesc{{
			MethodName: "Ping",
			Handler: func(_ any, ctx context.Context, _ func(any) error, _ grpc.UnaryServerInterceptor) (any, error) {
				_, err := entrygrpc.DispatchRoute(ctx, dispatcher, entrygrpc.Request{Method: "/demo.Demo/Ping"})
				return &emptypb.Empty{}, err
			},
		}},
	}, struct{}{})
}
