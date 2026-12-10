package main

import (
	"context"
	"embed"
	"flag"
	"fmt"
	"github.com/darkerjoe/liongo/apientry"
	"log"
	"os"
	"os/signal"
	"time"

	liongo "github.com/darkerjoe/liongo"
	"github.com/darkerjoe/liongo/core"
	"github.com/darkerjoe/liongo/ddd"
	"github.com/darkerjoe/liongo/dev/examples/ddd-task/task/infra"
	"github.com/darkerjoe/liongo/dev/examples/ddd-task/task/service"
	"github.com/darkerjoe/liongo/internal/observability/prometheus"
	"github.com/darkerjoe/liongo/internal/x/envx"
	"github.com/darkerjoe/liongo/orm/migrate"
)

//go:embed migrations
var migrationsFS embed.FS

func main() {
	addr := flag.String("addr", ":8084", "listen address")
	dsn := flag.String("dsn", "", "MySQL DSN; fallback to LIONGO_MYSQL_DSN / LIONGO_MYSQL_USER")
	opsToken := flag.String("ops-token", "", "ops endpoint token; empty means loopback only")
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
	projection, err := infra.NewTaskProjection(db)
	if err != nil {
		log.Fatal(err)
	}
	publisher := infra.NewPublisher(db)

	create := service.NewCreate(repo, projection)
	update := service.NewUpdate(repo, projection)
	del := service.NewDelete(repo, projection)
	restore := service.NewRestore(repo, projection)
	searchSvc := service.NewSearch(repo)
	patch := service.NewPatch(repo, projection)

	registry := ddd.NewRegistry()
	registry.MustRegister("task", "create", func() ddd.Service { return create })
	registry.MustRegister("task", "update", func() ddd.Service { return update })
	registry.MustRegister("task", "delete", func() ddd.Service { return del })
	registry.MustRegister("task", "restore", func() ddd.Service { return restore })
	registry.MustRegister("task", "search", func() ddd.Service { return searchSvc })
	registry.MustRegister("task", "patch", func() ddd.Service { return patch })

	table := liongo.NewRouteTable()
	metricsRegistry := prometheus.New()
	table.Route(apientry.RouteArgs{
		Pattern: "/ping",
		Method:  "GET",
		Handler: func(_ apientry.Request, res apientry.Response) {
			_ = res.SetCode(200).SetData("pong").Send()
		},
	})
	table.Route(apientry.RouteArgs{
		Pattern: "/outbox",
		Method:  "GET",
		Handler: func(req apientry.Request, res apientry.Response) {
			if !opsAllowed(req, *opsToken) {
				_ = res.SetCode(404).SetData("not found").Send()
				return
			}
			metrics, err := infra.Metrics(req.Ctx(), db, "ddd_event_outbox", "ddd_event_outbox_dead")
			if err != nil {
				_ = res.SetCode(500).SetData(map[string]any{"error": err.Error()}).Send()
				return
			}
			res.SetHeaders("Content-Type", "application/json; charset=utf-8")
			_ = res.SetCode(200).SetData(metrics).Send()
		},
	})
	table.Route(apientry.RouteArgs{
		Pattern: "/metrics",
		Method:  "GET",
		Handler: func(req apientry.Request, res apientry.Response) {
			if !opsAllowed(req, *opsToken) {
				_ = res.SetCode(404).SetData("not found").Send()
				return
			}
			body, err := infra.OutboxPrometheus(req.Ctx(), db, "ddd_event_outbox", "ddd_event_outbox_dead")
			if err != nil {
				_ = res.SetCode(500).SetData(err.Error()).Send()
				return
			}
			body = metricsRegistry.Render() + body + infra.DBStatsPrometheus(db)
			res.SetHeaders("Content-Type", "text/plain; version=0.0.4; charset=utf-8")
			_ = res.SetCode(200).SetData(body).Send()
		},
	})
	if err := table.Builder(); err != nil {
		log.Fatal(err)
	}

	app, err := liongo.New(liongo.Options{
		Addr:            *addr,
		Table:           table,
		Fallback:        ddd.NewDispatcher(registry).Handler(),
		Metrics:         metricsRegistry,
		ReadTimeout:     5 * time.Second,
		WriteTimeout:    10 * time.Second,
		ShutdownTimeout: 5 * time.Second,
	})
	if err != nil {
		log.Fatal(err)
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()

	go infra.RunRelay(ctx, db, publisher, 2*time.Second)

	log.Printf("create: curl -X POST -d 'title=demo' http://127.0.0.1%s/en/task/create", *addr)
	log.Printf("update: curl -X POST -d 'title=demo2' http://127.0.0.1%s/en/task/update/<id>", *addr)
	log.Printf("delete: curl -X POST http://127.0.0.1%s/en/task/delete/<id>", *addr)
	log.Printf("restore: curl -X POST http://127.0.0.1%s/en/task/restore/<id>", *addr)
	log.Printf("search: curl -X POST -H 'Content-Type: application/json' -d '{\"where\":[]}' http://127.0.0.1%s/en/task/search", *addr)
	log.Printf("metrics: curl http://127.0.0.1%s/en/system/health/metrics", *addr)
	log.Printf("outbox:  curl http://127.0.0.1%s/en/system/health/outbox", *addr)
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
