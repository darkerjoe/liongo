package liongo

import (
	"github.com/darkerjoe/liongo/apientry"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func writeProjectConfig(t *testing.T, root, name, body string) {
	t.Helper()
	dir := filepath.Join(root, "configs")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, name), []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestNewLoadsConfigAndRoutes(t *testing.T) {
	root := t.TempDir()
	writeProjectConfig(t, root, "app.json", `{
		"server":{"addr":":9090","read_timeout":"3s"},
		"components":{"request":"api","response":"text","router":"v0.0.1"}
	}`)
	writeProjectConfig(t, root, "routes.json", `{
		"routes":[{"id":"ping","method":"GET","path":"/ping","handler":"ping"}]
	}`)

	app, err := New(Options{
		RootDir: root,
		Handlers: map[string]apientry.Handler{
			"ping": func(_ apientry.Request, res apientry.Response) {
				_ = res.SetCode(http.StatusOK).SetData("pong").Send()
			},
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	defer app.Close()

	if app.opts.Addr != ":9090" || app.opts.ReadTimeout.String() != "3s" {
		t.Fatalf("opts = %+v", app.opts)
	}
	if got := app.Config().Get("app.server.addr", ""); got != ":9090" {
		t.Fatalf("config addr = %v", got)
	}

	recorder := httptest.NewRecorder()
	app.Handler().ServeHTTP(recorder, httptest.NewRequest("GET", "/en/app/demo/ping", nil))
	if recorder.Code != http.StatusOK || recorder.Body.String() != "pong" {
		t.Fatalf("status=%d body=%s", recorder.Code, recorder.Body.String())
	}
}

func TestNewExplicitOptionsOverrideConfig(t *testing.T) {
	root := t.TempDir()
	writeProjectConfig(t, root, "app.json", `{"server":{"addr":":9090"}}`)
	writeProjectConfig(t, root, "routes.json", `{"routes":[{"method":"GET","path":"/ping","handler":"ping"}]}`)

	app, err := New(Options{
		RootDir: root,
		Addr:    ":9999",
		Handlers: map[string]apientry.Handler{
			"ping": func(apientry.Request, apientry.Response) {},
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	defer app.Close()
	if app.opts.Addr != ":9999" {
		t.Fatalf("addr = %q", app.opts.Addr)
	}
}

func TestLoadConfigFacade(t *testing.T) {
	root := t.TempDir()
	writeProjectConfig(t, root, "app.json", `{"server":{"addr":":7070"}}`)

	cfg, err := LoadConfig(filepath.Join(root, "configs"))
	if err != nil {
		t.Fatal(err)
	}
	if got := cfg.Get("app.server.addr", ""); got != ":7070" {
		t.Fatalf("addr = %v", got)
	}
}

func TestNewNamedMiddlewareAndFallback(t *testing.T) {
	root := t.TempDir()
	writeProjectConfig(t, root, "app.json", `{
		"middleware":["mw"],
		"fallback":"fb"
	}`)

	table := NewRouteTable()
	table.Route(apientry.RouteArgs{Pattern: "/ping", Method: "GET", Handler: func(apientry.Request, apientry.Response) {}})
	if err := table.Builder(); err != nil {
		t.Fatal(err)
	}

	app, err := New(Options{
		RootDir: root,
		Table:   table,
		Middlewares: map[string]func(http.Handler) http.Handler{
			"mw": func(next http.Handler) http.Handler {
				return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
					w.Header().Set("X-Middleware", "mw")
					next.ServeHTTP(w, r)
				})
			},
		},
		Fallbacks: map[string]apientry.Handler{
			"fb": func(_ apientry.Request, res apientry.Response) {
				_ = res.SetCode(http.StatusOK).SetData("fallback").Send()
			},
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	defer app.Close()

	recorder := httptest.NewRecorder()
	app.Handler().ServeHTTP(recorder, httptest.NewRequest("GET", "/en/app/demo/nope", nil))
	if recorder.Header().Get("X-Middleware") != "mw" {
		t.Fatalf("middleware header missing: %v", recorder.Header())
	}
	if recorder.Body.String() != "fallback" {
		t.Fatalf("body = %s", recorder.Body.String())
	}
}

func TestNewMissingNamedMiddleware(t *testing.T) {
	root := t.TempDir()
	writeProjectConfig(t, root, "app.json", `{"middleware":["missing"]}`)
	table := NewRouteTable()
	table.Route(apientry.RouteArgs{Pattern: "/ping", Method: "GET", Handler: func(apientry.Request, apientry.Response) {}})
	if err := table.Builder(); err != nil {
		t.Fatal(err)
	}
	_, err := New(Options{RootDir: root, Table: table})
	if err == nil || !strings.Contains(err.Error(), "middleware") {
		t.Fatalf("err = %v", err)
	}
}

func TestNewRouteTarget(t *testing.T) {
	root := t.TempDir()
	writeProjectConfig(t, root, "routes.json", `{
		"routes":[{"method":"GET","path":"/target","target":"test:target"}]
	}`)

	app, err := New(Options{
		RootDir: root,
		Targets: map[string]apientry.Handler{
			"test:target": func(_ apientry.Request, res apientry.Response) {
				_ = res.SetCode(http.StatusOK).SetData("target").Send()
			},
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	defer app.Close()

	recorder := httptest.NewRecorder()
	app.Handler().ServeHTTP(recorder, httptest.NewRequest("GET", "/en/app/demo/target", nil))
	if recorder.Body.String() != "target" {
		t.Fatalf("body = %s", recorder.Body.String())
	}
}

func TestNewMissingNamedFallback(t *testing.T) {
	root := t.TempDir()
	writeProjectConfig(t, root, "app.json", `{"fallback":"missing"}`)
	table := NewRouteTable()
	table.Route(apientry.RouteArgs{Pattern: "/ping", Method: "GET", Handler: func(apientry.Request, apientry.Response) {}})
	if err := table.Builder(); err != nil {
		t.Fatal(err)
	}
	_, err := New(Options{RootDir: root, Table: table})
	if err == nil || !strings.Contains(err.Error(), "fallback") {
		t.Fatalf("err = %v", err)
	}
}

func TestNewLoadsLoggerAndLang(t *testing.T) {
	root := t.TempDir()
	writeProjectConfig(t, root, "app.json", `{"components":{"logger":"default","lang":"default"}}`)
	writeProjectConfig(t, root, "logger.json", `{"default":{"driver":"file","level":"INFO","path":"`+filepath.ToSlash(filepath.Join(root, "logs"))+`"}}`)
	writeProjectConfig(t, root, "lang.json", `{"default":{"driver":"texter"}}`)

	table := NewRouteTable()
	table.Route(apientry.RouteArgs{Pattern: "/ping", Method: "GET", Handler: func(apientry.Request, apientry.Response) {}})
	if err := table.Builder(); err != nil {
		t.Fatal(err)
	}

	app, err := New(Options{RootDir: root, Table: table})
	if err != nil {
		t.Fatal(err)
	}
	defer app.Close()
	if app.opts.Logger == nil {
		t.Fatal("logger was not configured")
	}
	if app.opts.Lang == nil {
		t.Fatal("lang was not configured")
	}
	if app.Runtime() == nil || app.Config() == nil {
		t.Fatal("runtime/config not exposed")
	}
}

func TestNewRouteGroupPrefix(t *testing.T) {
	root := t.TempDir()
	writeProjectConfig(t, root, "routes.json", `{
		"groups":[{"prefix":"/api","routes":[{"method":"GET","path":"/ping","handler":"ping"}]}]
	}`)

	app, err := New(Options{
		RootDir: root,
		Handlers: map[string]apientry.Handler{
			"ping": func(_ apientry.Request, res apientry.Response) {
				_ = res.SetCode(http.StatusOK).SetData("pong").Send()
			},
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	defer app.Close()

	recorder := httptest.NewRecorder()
	app.Handler().ServeHTTP(recorder, httptest.NewRequest("GET", "/en/app/demo/api/ping", nil))
	if recorder.Code != http.StatusOK || recorder.Body.String() != "pong" {
		t.Fatalf("status=%d body=%s", recorder.Code, recorder.Body.String())
	}
}

func TestNewRouteMissingHandler(t *testing.T) {
	root := t.TempDir()
	writeProjectConfig(t, root, "routes.json", `{"routes":[{"method":"GET","path":"/ping","handler":"missing"}]}`)

	_, err := New(Options{RootDir: root})
	if err == nil || !strings.Contains(err.Error(), "not registered") {
		t.Fatalf("err = %v", err)
	}
}

func TestNewRouteWithTableHandler(t *testing.T) {
	root := t.TempDir()
	writeProjectConfig(t, root, "routes.json", `{"routes":[{"method":"GET","path":"/ping","handler":"ping"}]}`)

	table := NewRouteTable()
	table.RegisterHandler("ping", func(_ apientry.Request, res apientry.Response) {
		_ = res.SetCode(http.StatusOK).SetData("pong").Send()
	})

	app, err := New(Options{RootDir: root, Table: table})
	if err != nil {
		t.Fatal(err)
	}
	defer app.Close()

	recorder := httptest.NewRecorder()
	app.Handler().ServeHTTP(recorder, httptest.NewRequest("GET", "/en/app/demo/ping", nil))
	if recorder.Body.String() != "pong" {
		t.Fatalf("body = %s", recorder.Body.String())
	}
}

func TestNewRoutesWithBuiltTable(t *testing.T) {
	root := t.TempDir()
	writeProjectConfig(t, root, "routes.json", `{"routes":[{"method":"GET","path":"/ping","handler":"ping"}]}`)

	table := NewRouteTable()
	table.Route(apientry.RouteArgs{
		Pattern: "/x",
		Method:  "GET",
		Handler: func(apientry.Request, apientry.Response) {},
	})
	if err := table.Builder(); err != nil {
		t.Fatal(err)
	}

	_, err := New(Options{RootDir: root, Table: table})
	if err == nil || !strings.Contains(err.Error(), "after RouteTable.Builder") {
		t.Fatalf("err = %v", err)
	}
}
