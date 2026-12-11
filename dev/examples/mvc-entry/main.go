package main

import (
	"log"
	"net/http"

	"github.com/darkerjoe/liongo/mvc"
	"github.com/darkerjoe/liongo/mvc/view"
)

type demoController struct{}

func (*demoController) Ping(ctx *mvc.Context) (any, error) {
	return map[string]any{"message": "pong", "args": ctx.Args}, nil
}

func main() {
	dispatcher := mvc.New(mvc.Options{View: view.NewJSON()})
	dispatcher.Controller("demo", &demoController{})

	log.Println("MVC: http://127.0.0.1:8082/en/demo/ping")
	if err := http.ListenAndServe(":8082", dispatcher); err != nil {
		log.Fatal(err)
	}
}
