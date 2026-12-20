// +----------------------------------------------------------------------
// | darkerjoe [ TheNightGaveMeBlackEyes,ButIUseThemToSearchForLight ]
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Author: darkerjoe <xujoehall@gmail.com> | <gzxuchao@163.com>
// +----------------------------------------------------------------------
// | Description: 单元测试：entry_grpc_mq_test.go
// +----------------------------------------------------------------------

package liongo

import (
	"context"
	"net"
	"testing"

	"github.com/darkerjoe/liongo/v8/core"
	entrygrpc "github.com/darkerjoe/liongo/v8/internal/entry/grpc"
	"github.com/darkerjoe/liongo/v8/internal/entry/mq"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/test/bufconn"
	"google.golang.org/protobuf/types/known/emptypb"
)

func TestGRPCEntryDispatch(t *testing.T) {
	app, err := New(Options{
		APIUseRoute: true,
		Bindings: []core.Binding{
			{Protocol: "grpc", Operation: "/demo.Demo/Ping", Target: "/demo.Demo/Ping", Action: "ping"},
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

	listener := bufconn.Listen(1024 * 1024)
	server := grpc.NewServer()
	server.RegisterService(&grpc.ServiceDesc{
		ServiceName: "demo.Demo",
		HandlerType: (*any)(nil),
		Methods: []grpc.MethodDesc{{
			MethodName: "Ping",
			Handler: func(_ any, ctx context.Context, _ func(any) error, _ grpc.UnaryServerInterceptor) (any, error) {
				_, err := entrygrpc.DispatchRoute(ctx, app, entrygrpc.Request{Method: "/demo.Demo/Ping"})
				return &emptypb.Empty{}, err
			},
		}},
	}, struct{}{})
	go func() { _ = server.Serve(listener) }()
	defer server.Stop()

	conn, err := grpc.NewClient("passthrough:///bufnet",
		grpc.WithContextDialer(func(context.Context, string) (net.Conn, error) { return listener.Dial() }),
		grpc.WithTransportCredentials(insecure.NewCredentials()),
	)
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()
	if err := conn.Invoke(context.Background(), "/demo.Demo/Ping", &emptypb.Empty{}, &emptypb.Empty{}); err != nil {
		t.Fatal(err)
	}
}

type oneConsumer struct {
	message mq.Message
	ack     bool
}

func (c *oneConsumer) Consume(ctx context.Context, handler mq.Handler) error {
	ack, _, err := handler(ctx, c.message)
	c.ack = ack
	return err
}

func TestMQEntryDispatch(t *testing.T) {
	app, err := New(Options{
		APIUseRoute: true,
		Bindings: []core.Binding{
			{Protocol: "mq", Operation: "task.created", Target: "tasks", Action: "task.created"},
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	defer app.Close()
	if err := app.RegisterAction("task.created", func(context.Context, core.Invocation) (core.Reply, error) {
		return core.Reply{Code: "ok"}, nil
	}); err != nil {
		t.Fatal(err)
	}
	consumer := &oneConsumer{message: mq.Message{ID: "m1", Topic: "tasks", Action: "task.created"}}
	entry, err := mq.New(map[string]any{"consumer": consumer, "use_route": true})
	if err != nil {
		t.Fatal(err)
	}
	if err := entry.Run(context.Background(), app); err != nil {
		t.Fatal(err)
	}
	if !consumer.ack {
		t.Fatal("message was not acked")
	}
}
