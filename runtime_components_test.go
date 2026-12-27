// +----------------------------------------------------------------------
// | darkerjoe [ TheNightGaveMeBlackEyes,ButIUseThemToSearchForLight ]
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Author: darkerjoe <xujoehall@gmail.com> | <gzxuchao@163.com>
// +----------------------------------------------------------------------
// | Description: Runtime component accessors and runner configuration tests
// +----------------------------------------------------------------------
package liongo

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"

	"github.com/darkerjoe/liongo/core"
	_ "github.com/darkerjoe/liongo/internal/cache"
	"github.com/darkerjoe/liongo/internal/entry/api"
	localfs "github.com/darkerjoe/liongo/internal/filesystem/local"
	_ "github.com/darkerjoe/liongo/internal/lang"
	_ "github.com/darkerjoe/liongo/internal/notifier/webhook"
	_ "github.com/darkerjoe/liongo/internal/session/memory"
	_ "github.com/darkerjoe/liongo/internal/validate"
)

type runtimeRequest struct {
	api.Request
	req *http.Request
	rw  http.ResponseWriter
}

func (r runtimeRequest) HR() *http.Request       { return r.req }
func (r runtimeRequest) RW() http.ResponseWriter { return r.rw }

func runtimeConfig(t *testing.T) *core.Config {
	t.Helper()
	cfg := &core.Config{}
	cfg.Set(map[string]any{
		"app": map[string]any{"components": map[string]any{
			"db": "default", "cache": "default", "validate": "default", "filesystem": "default",
			"notifier": "default", "session": "default", "lang": "default",
		}},
		"db": map[string]any{
			"default":  map[string]any{"driver": "memory"},
			"nodriver": map[string]any{"host": "127.0.0.1"},
			"scalar":   "invalid",
		},
		"cache": map[string]any{"default": map[string]any{"driver": "smap"}},
		"validate": map[string]any{"default": map[string]any{
			"driver": "default", "lang": "default",
		}},
		"filesystem": map[string]any{"default": map[string]any{
			"driver": "local", "root": filepath.Join(t.TempDir(), "storage"), "max_upload_size": int64(1024),
		}},
		"notifier": map[string]any{"default": map[string]any{
			"driver": "webhook", "url": "http://127.0.0.1:1/hook",
		}},
		"session": map[string]any{"default": map[string]any{"driver": "memory"}},
		"lang":    map[string]any{"default": map[string]any{"driver": "texter"}},
	})
	return cfg
}

func TestRuntimeComponentAccessors(t *testing.T) {
	cfg := runtimeConfig(t)
	app := newTestAppWithOptions(t, Options{Config: cfg, MaxBodySize: 2 << 20})
	t.Cleanup(func() { _ = app.Close() })
	runtime := app.Runtime()
	if runtime == nil || runtime.App() != app || runtime.Config() != cfg {
		t.Fatalf("runtime=%v app=%v config=%v", runtime, runtime.App(), runtime.Config())
	}
	lang, err := runtime.resolveLang("")
	if err != nil || lang == nil {
		t.Fatalf("resolveLang=%v err=%v", lang, err)
	}

	db, err := runtime.DB("")
	if err != nil || db == nil {
		t.Fatalf("DB=%v err=%v", db, err)
	}
	if cached, err := runtime.DB("default"); err != nil || cached != db {
		t.Fatalf("cached DB=%v err=%v", cached, err)
	}
	if _, err := runtime.DB("missing"); err == nil || !strings.Contains(err.Error(), "is not configured") {
		t.Fatalf("missing DB error=%v", err)
	}
	if _, err := runtime.DB("nodriver"); err == nil || !strings.Contains(err.Error(), "driver is required") {
		t.Fatalf("driver DB error=%v", err)
	}
	if _, err := runtime.DB("scalar"); err == nil || !strings.Contains(err.Error(), "must be an object") {
		t.Fatalf("scalar DB error=%v", err)
	}

	cache, err := runtime.Cache("")
	if err != nil || cache == nil {
		t.Fatalf("Cache=%v err=%v", cache, err)
	}
	if cached, err := runtime.Cache("default"); err != nil || cached != cache {
		t.Fatalf("cached Cache=%v err=%v", cached, err)
	}
	if _, err := runtime.Cache("missing"); err == nil {
		t.Fatal("missing cache should fail")
	}

	validator, err := runtime.Validate("")
	if err != nil || validator == nil {
		t.Fatalf("Validate=%v err=%v", validator, err)
	}
	if cached, err := runtime.Validate("default"); err != nil || cached != validator {
		t.Fatalf("cached Validate=%v err=%v", cached, err)
	}

	filesystem, err := runtime.FileSystem("")
	if err != nil || filesystem == nil {
		t.Fatalf("FileSystem=%v err=%v", filesystem, err)
	}
	if cached, err := runtime.FileSystem("default"); err != nil || cached != filesystem {
		t.Fatalf("cached FileSystem=%v err=%v", cached, err)
	}
	smallApp := newTestAppWithOptions(t, Options{Config: runtimeConfig(t)})
	t.Cleanup(func() { _ = smallApp.Close() })
	if _, err := smallApp.Runtime().FileSystem(""); err == nil || !strings.Contains(err.Error(), "max_upload_size") {
		t.Fatalf("filesystem body limit error=%v", err)
	}
	override, err := localfs.New(map[string]any{"root": t.TempDir()})
	if err != nil {
		t.Fatal(err)
	}
	overrideApp := newTestAppWithOptions(t, Options{Config: runtimeConfig(t), FileSystem: override})
	t.Cleanup(func() { _ = overrideApp.Close() })
	if got, err := overrideApp.Runtime().FileSystem("anything"); err != nil || got != override {
		t.Fatalf("override filesystem=%v err=%v", got, err)
	}

	notifier, err := runtime.Notifier("")
	if err != nil || notifier == nil {
		t.Fatalf("Notifier=%v err=%v", notifier, err)
	}
	if cached, err := runtime.Notifier("default"); err != nil || cached != notifier {
		t.Fatalf("cached Notifier=%v err=%v", cached, err)
	}
	if _, err := runtime.Notifier("missing"); err == nil {
		t.Fatal("missing notifier should fail")
	}

	if _, err := runtime.Session("", nil); err == nil || !strings.Contains(err.Error(), "request is nil") {
		t.Fatalf("nil session request error=%v", err)
	}
	session, err := runtime.Session("", runtimeRequest{
		req: httptest.NewRequest(http.MethodGet, "/", nil),
		rw:  httptest.NewRecorder(),
	})
	if err != nil || session == nil {
		t.Fatalf("Session=%v err=%v", session, err)
	}
	if _, err := runtime.Session("missing", runtimeRequest{}); err == nil {
		t.Fatal("missing session should fail")
	}

	var nilRuntime *Runtime
	if nilRuntime.App() != nil || nilRuntime.Config() != nil || nilRuntime.Close() != nil {
		t.Fatal("nil runtime guards failed")
	}
	var nilApp *App
	if nilApp.Config() != nil || nilApp.Runtime() != nil || nilApp.Close() != nil {
		t.Fatal("nil app guards failed")
	}
	if err := runtime.Close(); err != nil {
		t.Fatalf("runtime Close error=%v", err)
	}
	if err := runtime.Close(); err != nil {
		t.Fatalf("second runtime Close error=%v", err)
	}
}

func TestRunnerConfiguration(t *testing.T) {
	app := newTestAppWithOptions(t, Options{
		Config: runtimeConfig(t),
		Addr:   "127.0.0.1:0",
		Entries: map[string]map[string]any{
			"custom": {"flag": true},
			"mq":     {"driver": "mq"},
		},
		Bindings: []core.Binding{},
	})
	defer app.Close()

	if app.API().Handler() == nil {
		t.Fatal("API runner should expose an HTTP handler")
	}
	if app.Request("api").Handler() == nil {
		t.Fatal("custom request runner should expose an HTTP handler")
	}
	if app.CLI().Handler() != nil {
		t.Fatal("CLI runner should not expose an HTTP handler")
	}
	if app.Entry("custom").Handler() != nil {
		t.Fatal("custom entry should not expose an HTTP handler")
	}
	unknown := app.Entry("missing")
	if unknown.Handler() != nil {
		t.Fatal("unknown entry should not expose an HTTP handler")
	}
	if err := unknown.Run(context.Background()); err == nil {
		t.Fatal("unknown entry should fail to run")
	}
	if err := app.Entry("custom").Run(context.Background()); err == nil {
		t.Fatal("custom entry without factory should fail to run")
	}

	apiConfig := app.entryConfig("api", "api")
	if apiConfig["addr"] != "127.0.0.1:0" || apiConfig["use_route"] != false {
		t.Fatalf("api config=%v", apiConfig)
	}
	cliConfig := app.entryConfig("cli", "")
	if cliConfig["commands"] == nil || cliConfig["use_route"] != false {
		t.Fatalf("cli config=%v", cliConfig)
	}
	if app.entryConfig("missing", "") != nil {
		t.Fatal("missing entry config should be nil")
	}

	var nilRunner *Runner
	if nilRunner.Handler() != nil {
		t.Fatal("nil runner handler should be nil")
	}
	if err := nilRunner.Run(context.Background()); err == nil {
		t.Fatal("nil runner should fail")
	}
	runner := &Runner{err: errors.New("entry failed")}
	if err := runner.Run(context.Background()); err == nil {
		t.Fatal("runner with entry error should fail")
	}
}
