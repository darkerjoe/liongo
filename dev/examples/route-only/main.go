// +----------------------------------------------------------------------
// | darkerjoe [ TheNightGaveMeBlackEyes,ButIUseThemToSearchForLight ]
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Author: darkerjoe <xujoehall@gmail.com> | <gzxuchao@163.com>
// +----------------------------------------------------------------------
// | Description: 程序入口：dev/examples/route-only
// +----------------------------------------------------------------------

package main

import (
	"context"
	"log"
	"os"
	"os/signal"

	liongo "github.com/darkerjoe/liongo/v8"
	"github.com/darkerjoe/liongo/v8/core"
)

func main() {
	app, err := liongo.New(liongo.Options{
		Addr:        ":8080",
		APIUseRoute: true,
		CLIUseRoute: true,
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
	if err := app.RegisterRoute(&core.RouteSpec{
		RouteName:  "ping",
		ActionName: "ping",
		Protocols:  []string{"http"},
		Operations: []string{"GET"},
		Target:     "/ping",
	}); err != nil {
		log.Fatal(err)
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()
	log.Println("GET http://127.0.0.1:8080/ping")
	if err := app.API().Run(ctx); err != nil {
		log.Fatal(err)
	}
}
