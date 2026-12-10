package liongo

import (
	"context"
	"github.com/darkerjoe/liongo/apientry"
	"net/http/httptest"
	"path/filepath"
	"testing"

	"github.com/darkerjoe/liongo/core"
	"github.com/darkerjoe/liongo/internal/request"
)

type fakeNotifier struct{}

func (fakeNotifier) Channel() string { return "fake-test" }
func (fakeNotifier) Send(context.Context, core.Message) error {
	return nil
}

func TestRuntimeFileSystem(t *testing.T) {
	oldBodySize := request.MaxBodySize
	defer request.SetMaxBodySize(oldBodySize)

	root := t.TempDir()
	storage := filepath.Join(root, "storage")
	writeProjectConfig(t, root, "app.json", `{
		"server":{"max_body_size": 20971520},
		"components":{"filesystem":"default"}
	}`)
	writeProjectConfig(t, root, "filesystem.json", `{"default":{
		"driver":"local",
		"root":"`+filepath.ToSlash(storage)+`",
		"base_url":"/files",
		"public":true
	}}`)

	table := NewRouteTable()
	table.Route(apientry.RouteArgs{Pattern: "/ping", Method: "GET", Handler: func(apientry.Request, apientry.Response) {}})
	if err := table.Builder(); err != nil {
		t.Fatal(err)
	}
	rt, err := Bootstrap(Options{RootDir: root, Table: table})
	if err != nil {
		t.Fatal(err)
	}
	defer rt.Close()

	fs, err := rt.FileSystem("")
	if err != nil {
		t.Fatal(err)
	}
	if err := fs.WriteFile("hello.txt", []byte("hello"), 0o644); err != nil {
		t.Fatal(err)
	}
	data, err := fs.ReadFile("hello.txt")
	if err != nil || string(data) != "hello" {
		t.Fatalf("data = %q, err = %v", data, err)
	}
	if app := rt.App(); app.opts.MaxBodySize != 20971520 {
		t.Fatalf("max body = %d", app.opts.MaxBodySize)
	}
}

func TestRuntimeFileCache(t *testing.T) {
	root := t.TempDir()
	writeProjectConfig(t, root, "app.json", `{
		"server":{"max_body_size": 20971520},
		"components":{"cache":"default","filesystem":"default"}
	}`)
	writeProjectConfig(t, root, "filesystem.json", `{"default":{"driver":"local","root":"`+filepath.ToSlash(filepath.Join(root, "storage"))+`"}}`)
	writeProjectConfig(t, root, "cache.json", `{"default":{"driver":"file","filesystem":"default","prefix":"cache"}}`)

	table := NewRouteTable()
	table.Route(apientry.RouteArgs{Pattern: "/ping", Method: "GET", Handler: func(apientry.Request, apientry.Response) {}})
	if err := table.Builder(); err != nil {
		t.Fatal(err)
	}
	rt, err := Bootstrap(Options{RootDir: root, Table: table})
	if err != nil {
		t.Fatal(err)
	}
	defer rt.Close()

	cache, err := rt.Cache("")
	if err != nil {
		t.Fatal(err)
	}
	cache.Set("key", "value", 0)
	if value, ok := cache.Get("key", nil); !ok || value != "value" {
		t.Fatalf("value = %v, ok = %v", value, ok)
	}
}

func TestRuntimeLazyComponents(t *testing.T) {
	core.RegisterNotifier("fake-test", func(map[string]any) (core.Notifier, error) {
		return fakeNotifier{}, nil
	})

	root := t.TempDir()
	writeProjectConfig(t, root, "app.json", `{
		"components":{
			"cache":"default","session":"default",
			"validate":"default","notifier":"default","lang":"default"
		}
	}`)
	writeProjectConfig(t, root, "cache.json", `{"default":{"driver":"smap","max_items":10}}`)
	writeProjectConfig(t, root, "session.json", `{"default":{"driver":"memory","secret":"test-secret"}}`)
	writeProjectConfig(t, root, "validate.json", `{"default":{"driver":"default","locale":"en","lang":"default"}}`)
	writeProjectConfig(t, root, "lang.json", `{"default":{"driver":"texter"}}`)
	writeProjectConfig(t, root, "notifier.json", `{"default":{"driver":"fake-test"}}`)

	table := NewRouteTable()
	table.Route(apientry.RouteArgs{Pattern: "/ping", Method: "GET", Handler: func(apientry.Request, apientry.Response) {}})
	if err := table.Builder(); err != nil {
		t.Fatal(err)
	}

	rt, err := Bootstrap(Options{RootDir: root, Table: table})
	if err != nil {
		t.Fatal(err)
	}
	defer rt.Close()

	cache, err := rt.Cache("")
	if err != nil {
		t.Fatal(err)
	}
	cache.Set("k", "v", 60)
	if value, ok := cache.Get("k", nil); !ok || value != "v" {
		t.Fatalf("cache value = %v, %v", value, ok)
	}

	req := request.NewApi(httptest.NewRecorder(), httptest.NewRequest("GET", "/en/app/demo/ping", nil))
	session, err := rt.Session("", req)
	if err != nil {
		t.Fatal(err)
	}
	if session == nil {
		t.Fatal("session is nil")
	}

	validator, err := rt.Validate("")
	if err != nil {
		t.Fatal(err)
	}
	if errs := validator.Var("", "required"); len(errs["value"]) == 0 {
		t.Fatalf("required should fail: %v", errs)
	}

	notifier, err := rt.Notifier("")
	if err != nil {
		t.Fatal(err)
	}
	if notifier.Channel() != "fake-test" {
		t.Fatalf("channel = %s", notifier.Channel())
	}

	if _, err := rt.DB(""); err == nil {
		t.Fatal("missing db config should error")
	}
}
