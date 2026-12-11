package main

import (
	"context"
	"log"
	"os"
	"os/signal"

	liongo "github.com/darkerjoe/liongo"
	"github.com/darkerjoe/liongo/core"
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
