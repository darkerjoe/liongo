package main

import (
	"context"
	"embed"
	"flag"
	"fmt"
	"github.com/darkerjoe/liongo/apientry"
	"html/template"
	"log"
	"os"
	"os/signal"
	"time"

	liongo "github.com/darkerjoe/liongo"
	"github.com/darkerjoe/liongo/core"
	"github.com/darkerjoe/liongo/ddd/model"
	"github.com/darkerjoe/liongo/internal/x/envx"
	"github.com/darkerjoe/liongo/mvc"
	"github.com/darkerjoe/liongo/mvc/view"
	"github.com/darkerjoe/liongo/orm/migrate"
)

//go:embed views migrations
var assets embed.FS

const migrationsDir = "migrations"

func main() {
	addr := flag.String("addr", ":8081", "listen address")
	dsn := flag.String("dsn", "", "MySQL DSN; fallback to LIONGO_MYSQL_DSN / LIONGO_MYSQL_USER")
	flag.Parse()

	db, err := openDB(*dsn)
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	// 启动时执行迁移
	runner, err := migrate.New(db, "schema_migrations")
	if err != nil {
		log.Fatal(err)
	}
	if err := runner.AddFS(assets, migrationsDir); err != nil {
		log.Fatal(err)
	}
	if applied, err := runner.Up(context.Background()); err != nil {
		log.Fatal(err)
	} else if len(applied) > 0 {
		log.Printf("migrations applied: %v", applied)
	}

	// 1. 领域事件发布器: OrderPlaced -> 日志订阅者
	publisher := &model.PublisherBase{
		Routes: []model.PublisherRoute{{
			Event:      OrderPlaced{},
			Subscriber: []model.Subscriber{OrderCreatedLogger{}},
		}},
	}

	// 2. 仓储 + 应用服务
	repo, err := NewMysqlOrderRepository(db)
	if err != nil {
		log.Fatal(err)
	}
	service := NewOrderService(repo, publisher)
	seed(service)

	// 3. 视图: JSON 默认, HTML 可选
	htmlView, err := view.NewHTML(view.HTMLOptions{
		FS:     assets,
		Root:   "views",
		Layout: "layout.html",
		Debug:  true,
		FuncMap: template.FuncMap{
			"money": func(value any) string {
				return fmt.Sprintf("¥%v", value)
			},
		},
	})
	if err != nil {
		log.Fatal(err)
	}

	// 4. MVC 派发器: /en/order/...
	dispatcher := mvc.New(mvc.Options{
		View: view.NewNegotiator(view.NewJSON(), htmlView),
	})
	dispatcher.Controller("order", &OrderController{Svc: service})

	// 5. 显式路由(优先) + MVC 回退
	table := liongo.NewRouteTable()
	table.Route(apientry.RouteArgs{
		Pattern: "/ping",
		Method:  "GET",
		Handler: func(req apientry.Request, res apientry.Response) {
			_ = res.SetCode(200).SetData("pong").Send()
		},
	})
	if err := table.Builder(); err != nil {
		log.Fatal(err)
	}

	app, err := liongo.New(liongo.Options{
		Addr:            *addr,
		Table:           table,
		Fallback:        dispatcher.Handler(),
		ReadTimeout:     5 * time.Second,
		WriteTimeout:    10 * time.Second,
		ShutdownTimeout: 5 * time.Second,
	})
	if err != nil {
		log.Fatal(err)
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()

	log.Printf("HTML 列表: http://127.0.0.1%s/en/order/list", *addr)
	log.Printf("JSON 列表: http://127.0.0.1%s/en/order/list.json", *addr)
	log.Printf("详情:     http://127.0.0.1%s/en/order/detail/<id>", *addr)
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

// seed 空表时插入两条示例数据
func seed(service *OrderService) {
	page, err := service.List(context.Background(), 1, 1)
	if err != nil {
		log.Printf("seed check: %v", err)
		return
	}
	if page.Total > 0 {
		return
	}
	for _, item := range []struct {
		name   string
		amount int64
	}{
		{"键盘", 399},
		{"显示器", 1999},
	} {
		if _, err := service.Place(context.Background(), item.name, item.amount); err != nil {
			log.Printf("seed: %v", err)
		}
	}
}
