// +----------------------------------------------------------------------
// | darkerjoe [ TheNightGaveMeBlackEyes,ButIUseThemToSearchForLight ]
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Author: darkerjoe <xujoehall@gmail.com> | <gzxuchao@163.com>
// +----------------------------------------------------------------------
// | Description: 程序入口：dev/examples/http-authz
// +----------------------------------------------------------------------

package main

import (
	"context"
	"log"
	"net/http"
	"os"

	liongo "github.com/darkerjoe/liongo/v8"
	"github.com/darkerjoe/liongo/v8/core"
	authzmysql "github.com/darkerjoe/liongo/v8/internal/authz/mysql"
	"github.com/darkerjoe/liongo/v8/internal/db/sqlite"
)

func main() {
	dsn := ":memory:"
	_ = os.Remove(dsn)
	db, err := sqlite.New(map[string]any{"dsn": dsn, "max_open_conns": 1, "max_idle_conns": 1})
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	authorizer, err := authzmysql.NewSQLite(map[string]any{
		"__db": db, "table_prefix": "authz_demo_", "audit": true,
	})
	if err != nil {
		log.Fatal(err)
	}
	if schema, ok := authorizer.(interface{ EnsureSchema(context.Context) error }); ok {
		if err := schema.EnsureSchema(context.Background()); err != nil {
			log.Fatal(err)
		}
	}
	if admin, ok := authorizer.(core.PolicyAdmin); ok {
		if err := admin.Grant(context.Background(), "t1", "user", "u1", "route", "/task/1", "task.read"); err != nil {
			log.Fatal(err)
		}
	}

	guard := liongo.NewAuthzGuard(liongo.AuthzGuardOptions{
		Authorizer: authorizer,
		Principal: func(context.Context, core.RouteRequest) (core.Principal, error) {
			return core.Principal{SubjectID: "u1", SubjectType: "user", HomeTenantID: "t1"}, nil
		},
	})

	app, err := liongo.New(liongo.Options{APIUseRoute: true})
	if err != nil {
		log.Fatal(err)
	}
	defer app.Close()

	if err := app.RegisterAction("task.read", func(context.Context, core.Invocation) (core.Reply, error) {
		return core.Reply{Data: map[string]any{"id": "1", "title": "demo"}}, nil
	}); err != nil {
		log.Fatal(err)
	}
	if err := app.RegisterRoute(&core.RouteSpec{
		RouteName:   "task.read",
		ActionName:  "task.read",
		Protocols:   []string{"http"},
		Operations:  []string{"GET"},
		Target:      "/task/{id}",
		RouteGuards: []core.Guard{guard},
	}); err != nil {
		log.Fatal(err)
	}

	log.Println("GET http://127.0.0.1:8085/task/1")
	if err := http.ListenAndServe(":8085", app.Handler()); err != nil {
		log.Fatal(err)
	}
}
