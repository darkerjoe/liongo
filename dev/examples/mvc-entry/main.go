// +----------------------------------------------------------------------
// | darkerjoe [ TheNightGaveMeBlackEyes,ButIUseThemToSearchForLight ]
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Author: darkerjoe <xujoehall@gmail.com> | <gzxuchao@163.com>
// +----------------------------------------------------------------------
// | Description: 程序入口：dev/examples/mvc-entry
// +----------------------------------------------------------------------

package main

import (
	"log"
	"net/http"

	"github.com/darkerjoe/liongo/v8/mvc"
	"github.com/darkerjoe/liongo/v8/mvc/view"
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
