// +----------------------------------------------------------------------
// | darkerjoe [ TheNightGaveMeBlackEyes,ButIUseThemToSearchForLight ]
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Author: darkerjoe <xujoehall@gmail.com> | <gzxuchao@163.com>
// +----------------------------------------------------------------------
// | Description: 程序入口：dev/examples/ddd-entry
// +----------------------------------------------------------------------

package main

import (
	"context"
	"log"
	"net/http"

	"github.com/darkerjoe/liongo/ddd/application/service"
	"github.com/darkerjoe/liongo/ddd/interfaces/dispatch"
)

type pingService struct{}

func (pingService) Execute(context.Context, service.Input) (any, error) {
	return map[string]any{"message": "pong"}, nil
}

func main() {
	registry := service.NewRegistry()
	registry.MustRegister("demo", "ping", func() service.Service { return pingService{} })
	dispatcher := dispatch.NewDispatcher(registry)

	log.Println("DDD: http://127.0.0.1:8083/en/demo/ping")
	if err := http.ListenAndServe(":8083", dispatcher); err != nil {
		log.Fatal(err)
	}
}
