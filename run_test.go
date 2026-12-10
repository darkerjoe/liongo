package liongo

import (
	"context"
	"github.com/darkerjoe/liongo/apientry"
	"os"
	"testing"
)

func TestAppEntryHandlers(t *testing.T) {
	table := NewRouteTable()
	table.Route(apientry.RouteArgs{Pattern: "/ping", Method: "GET", Handler: func(apientry.Request, apientry.Response) {}})
	if err := table.Builder(); err != nil {
		t.Fatal(err)
	}
	app, err := New(Options{Table: table})
	if err != nil {
		t.Fatal(err)
	}
	defer app.Close()
	if app.API().Handler() == nil {
		t.Fatal("api handler is nil")
	}
	if app.Request("api").Handler() == nil {
		t.Fatal("request handler is nil")
	}
	if app.Entry("api").Handler() == nil {
		t.Fatal("entry api handler is nil")
	}
	if app.Entry("cli").Handler() != nil {
		t.Fatal("entry cli handler should be nil")
	}
	if app.CLI().Handler() != nil {
		t.Fatal("cli handler should be nil")
	}
}

func TestAppCLI(t *testing.T) {
	table := NewRouteTable()
	table.Route(apientry.RouteArgs{
		Pattern: "/ping",
		Method:  "GET",
		Handler: func(_ apientry.Request, res apientry.Response) {
			_ = res.SetCode(200).SetData("pong").Send()
		},
	})
	if err := table.Builder(); err != nil {
		t.Fatal(err)
	}

	app, err := New(Options{Table: table})
	if err != nil {
		t.Fatal(err)
	}

	oldArgs := os.Args
	defer func() { os.Args = oldArgs }()
	os.Args = []string{"app", "-url", "http://localhost/en/app/demo/ping", "-method", "GET"}

	if err := app.CLI().Run(context.Background()); err != nil {
		t.Fatal(err)
	}
}
