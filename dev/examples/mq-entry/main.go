// +----------------------------------------------------------------------
// | darkerjoe [ TheNightGaveMeBlackEyes,ButIUseThemToSearchForLight ]
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Author: darkerjoe <xujoehall@gmail.com> | <gzxuchao@163.com>
// +----------------------------------------------------------------------
// | Description: 程序入口：dev/examples/mq-entry
// +----------------------------------------------------------------------

package main

import (
	"context"
	"log"

	liongo "github.com/darkerjoe/liongo/v8"
	"github.com/darkerjoe/liongo/v8/core"
	"github.com/darkerjoe/liongo/v8/internal/entry/mq"
)

type oneShotConsumer struct{}

func (oneShotConsumer) Consume(ctx context.Context, handler mq.Handler) error {
	ack, retry, err := handler(ctx, mq.Message{
		ID: "demo-1", Topic: "tasks", Action: "task.created",
		Payload: map[string]any{"id": "1"},
	})
	if err != nil {
		return err
	}
	log.Printf("ack=%v retry=%v", ack, retry)
	return nil
}

func main() {
	app, err := liongo.New(liongo.Options{
		APIUseRoute: true,
		Bindings: []core.Binding{
			{Protocol: "mq", Operation: "task.created", Target: "tasks", Action: "task.created"},
		},
		Entries: map[string]map[string]any{
			"mq": {
				"consumer":  oneShotConsumer{},
				"use_route": true,
			},
		},
	})
	if err != nil {
		log.Fatal(err)
	}
	defer app.Close()

	if err := app.RegisterAction("task.created", func(_ context.Context, invocation core.Invocation) (core.Reply, error) {
		log.Printf("message=%v payload=%v", invocation.StringAttr("mq.message_id"), invocation.Payload)
		return core.Reply{Code: "ok"}, nil
	}); err != nil {
		log.Fatal(err)
	}
	if err := app.Entry("mq").Run(context.Background()); err != nil {
		log.Fatal(err)
	}
}
