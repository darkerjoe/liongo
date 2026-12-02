package main

import (
	"context"
	"embed"
	"flag"
	"fmt"
	"html/template"
	"log"
	"os"
	"os/signal"
	"time"

	liongo "github.com/darkerjoe/liongo"
	"github.com/darkerjoe/liongo/core"
	"github.com/darkerjoe/liongo/ddd/model"
	"github.com/darkerjoe/liongo/mvc"
	"github.com/darkerjoe/liongo/mvc/view"
)

//go:embed views
var viewsFS embed.FS

func main() {
	addr := flag.String("addr", ":8081", "listen address")
	flag.Parse()

	// 1. 领域事件发布器: OrderPlaced -> 日志订阅者
	publisher := &model.PublisherBase{
		Routes: []model.PublisherRoute{{
			Event:      OrderPlaced{},
			Subscriber: []model.Subscriber{OrderCreatedLogger{}},
		}},
	}

	// 2. 应用服务(内存仓储, 预置两条数据)
	service := NewOrderService(publisher)

	// 3. 视图: JSON 默认, HTML 可选
	htmlView, err := view.NewHTML(view.HTMLOptions{
		FS:     viewsFS,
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
	table.Route(core.RouteArgs{
		Pattern: "/ping",
		Method:  "GET",
		Handler: func(req core.Request, res core.Response) {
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
