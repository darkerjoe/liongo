package main

import (
	"context"
	"log"
	"net/http"

	"github.com/darkerjoe/liongo/ddd"
)

type pingService struct{}

func (pingService) Execute(context.Context, ddd.Input) (any, error) {
	return map[string]any{"message": "pong"}, nil
}

func main() {
	registry := ddd.NewRegistry()
	registry.MustRegister("demo", "ping", func() ddd.Service { return pingService{} })
	dispatcher := ddd.NewDispatcher(registry)

	log.Println("DDD: http://127.0.0.1:8083/en/demo/ping")
	if err := http.ListenAndServe(":8083", dispatcher); err != nil {
		log.Fatal(err)
	}
}
