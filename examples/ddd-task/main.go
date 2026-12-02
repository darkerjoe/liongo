package main

import (
	"context"
	"embed"
	"flag"
	"fmt"
	"log"
	"os"
	"os/signal"
	"time"

	liongo "github.com/darkerjoe/liongo"
	"github.com/darkerjoe/liongo/core"
	"github.com/darkerjoe/liongo/ddd"
	"github.com/darkerjoe/liongo/examples/ddd-task/task/infra"
	"github.com/darkerjoe/liongo/examples/ddd-task/task/service"
	"github.com/darkerjoe/liongo/internal/x/envx"
	"github.com/darkerjoe/liongo/orm/migrate"
)

//go:embed migrations
var migrationsFS embed.FS

func main() {
	addr := flag.String("addr", ":8084", "listen address")
	dsn := flag.String("dsn", "", "MySQL DSN; fallback to LIONGO_MYSQL_DSN / LIONGO_MYSQL_USER")
	flag.Parse()

	db, err := openDB(*dsn)
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	runner, err := migrate.New(db, "ddd_task_migrations")
	if err != nil {
		log.Fatal(err)
	}
	if err := runner.AddFS(migrationsFS, "migrations"); err != nil {
		log.Fatal(err)
	}
	if applied, err := runner.Up(context.Background()); err != nil {
		log.Fatal(err)
	} else if len(applied) > 0 {
		log.Printf("migrations applied: %v", applied)
	}

	repo, err := infra.NewRepository(db)
	if err != nil {
		log.Fatal(err)
	}
	projection := infra.NewTaskProjection()
	publisher := infra.NewPublisher()

	registry := ddd.NewRegistry()
	registry.MustRegister("task", "create", func() ddd.Service {
		return service.NewCreate(repo, publisher, projection)
	})

	table := liongo.NewRouteTable()
	table.Route(core.RouteArgs{
		Pattern: "/ping",
		Method:  "GET",
		Handler: func(_ core.Request, res core.Response) {
			_ = res.SetCode(200).SetData("pong").Send()
		},
	})
	if err := table.Builder(); err != nil {
		log.Fatal(err)
	}
	app, err := liongo.New(liongo.Options{
		Addr:            *addr,
		Table:           table,
		Fallback:        ddd.NewDispatcher(registry).Handler(),
		ReadTimeout:     5 * time.Second,
		WriteTimeout:    10 * time.Second,
		ShutdownTimeout: 5 * time.Second,
	})
	if err != nil {
		log.Fatal(err)
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()

	log.Printf("create: curl -X POST -d 'title=demo' http://127.0.0.1%s/en/task/create", *addr)
	if err := app.Run(ctx); err != nil {
		log.Fatal(err)
	}
}

func openDB(flagDSN string) (core.Db, error) {
	dsn := flagDSN
	if dsn == "" {
		dsn = envx.String("LIONGO_MYSQL_DSN", "")
	}
	if dsn == "" {
		user, ok := envx.Lookup("LIONGO_MYSQL_USER")
		if !ok || user == "" {
			return nil, fmt.Errorf("set -dsn, LIONGO_MYSQL_DSN or LIONGO_MYSQL_USER")
		}
		dsn = fmt.Sprintf("%s:%s@tcp(%s:%s)/%s?charset=utf8mb4&parseTime=true&loc=Local",
			user,
			envx.String("LIONGO_MYSQL_PASSWORD", ""),
			envx.String("LIONGO_MYSQL_HOST", "127.0.0.1"),
			envx.String("LIONGO_MYSQL_PORT", "3306"),
			envx.String("LIONGO_MYSQL_DATABASE", "godevelop"),
		)
	}
	return liongo.NewMysqlWithConf(&liongo.MysqlOpts{Type: "mysql", DSN: dsn})
}
