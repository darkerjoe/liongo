// +----------------------------------------------------------------------
// | darkerjoe [ TheNightGaveMeBlackEyes,ButIUseThemToSearchForLight ]
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Author: darkerjoe <xujoehall@gmail.com> | <gzxuchao@163.com>
// +----------------------------------------------------------------------
// | Description: 单元测试：load_test.go
// +----------------------------------------------------------------------

package config

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/darkerjoe/liongo/v8/core"
)

func writeConfig(t *testing.T, root, name, body string) {
	t.Helper()
	dir := filepath.Join(root, "configs")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, name), []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestLoadRootAndComponents(t *testing.T) {
	root := t.TempDir()
	writeConfig(t, root, "app.json", `{"server":{"addr":":9090"},"components":{"request":"api"}}`)
	writeConfig(t, root, "routes.json", `{"routes":[{"id":"ping","method":"GET","path":"/ping","handler":"ping"}]}`)
	writeConfig(t, root, "db.json", `{"default":{"driver":"mysql","host":"127.0.0.1"}}`)

	result, err := Load(Options{RootDir: root})
	if err != nil {
		t.Fatal(err)
	}
	if result.RootDir != root {
		t.Fatalf("root = %q", result.RootDir)
	}
	if result.ConfigDir != filepath.Join(root, "configs") {
		t.Fatalf("config dir = %q", result.ConfigDir)
	}
	if got := result.Config.Get("app.server.addr", ""); got != ":9090" {
		t.Fatalf("addr = %v", got)
	}
	if got := result.Config.Get("db.default.host", ""); got != "127.0.0.1" {
		t.Fatalf("db host = %v", got)
	}
	if result.App.Components.Request != "api" {
		t.Fatalf("components = %+v", result.App.Components)
	}
	if len(result.Routes.Routes) != 1 || result.Routes.Routes[0].Handler != "ping" {
		t.Fatalf("routes = %+v", result.Routes)
	}
	if len(result.Files) != 3 {
		t.Fatalf("files = %v", result.Files)
	}
}

func TestLoadRelativeConfigDir(t *testing.T) {
	root := t.TempDir()
	dir := filepath.Join(root, "etc", "liongo")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "app.json"), []byte(`{"server":{"addr":":8081"}}`), 0o644); err != nil {
		t.Fatal(err)
	}

	result, err := Load(Options{RootDir: root, ConfigDir: "etc/liongo"})
	if err != nil {
		t.Fatal(err)
	}
	if result.ConfigDir != dir {
		t.Fatalf("config dir = %q, want %q", result.ConfigDir, dir)
	}
	if got := result.Config.Get("app.server.addr", ""); got != ":8081" {
		t.Fatalf("addr = %v", got)
	}
}

func TestLoadMissingAutoAndExplicit(t *testing.T) {
	root := t.TempDir()

	result, err := Load(Options{RootDir: root})
	if err != nil {
		t.Fatal(err)
	}
	if result.ConfigDir != "" || len(result.Files) != 0 {
		t.Fatalf("auto missing = %+v", result)
	}

	if _, err := Load(Options{RootDir: root, ConfigDir: "configs"}); err == nil {
		t.Fatal("explicit missing dir should error")
	}
}

func TestLoadDisabled(t *testing.T) {
	root := t.TempDir()
	result, err := Load(Options{RootDir: root, ConfigDir: "-"})
	if err != nil {
		t.Fatal(err)
	}
	if result.ConfigDir != "" || len(result.Files) != 0 {
		t.Fatalf("disabled = %+v", result)
	}
}

func TestLoadEnvRoot(t *testing.T) {
	root := t.TempDir()
	writeConfig(t, root, "app.json", `{"server":{"addr":":8082"}}`)

	result, err := Load(Options{Env: func(key string) string {
		if key == "LIONGO_ROOT" {
			return root
		}
		return ""
	}})
	if err != nil {
		t.Fatal(err)
	}
	if result.RootDir != root {
		t.Fatalf("root = %q", result.RootDir)
	}
	if got := result.Config.Get("app.server.addr", ""); got != ":8082" {
		t.Fatalf("addr = %v", got)
	}
}

func TestLoadExpandsEnvAndDefaults(t *testing.T) {
	root := t.TempDir()
	writeConfig(t, root, "app.json", `{"server":{"addr":"${APP_ADDR}","write_timeout":"${WRITE_TIMEOUT:7s}"}}`)
	if err := os.WriteFile(filepath.Join(root, "configs", ".env"), []byte("APP_ADDR=:7070\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	result, err := Load(Options{RootDir: root})
	if err != nil {
		t.Fatal(err)
	}
	if result.App.Server.Addr != ":7070" || result.App.Server.WriteTimeout != "7s" {
		t.Fatalf("app = %+v", result.App)
	}
}

func TestLoadEnvOSOverride(t *testing.T) {
	root := t.TempDir()
	writeConfig(t, root, "app.json", `{"server":{"addr":"${APP_ADDR}"}}`)
	if err := os.WriteFile(filepath.Join(root, "configs", ".env"), []byte("APP_ADDR=:7070\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	result, err := Load(Options{RootDir: root, Env: func(key string) string {
		if key == "APP_ADDR" {
			return ":9090"
		}
		return ""
	}})
	if err != nil {
		t.Fatal(err)
	}
	if result.App.Server.Addr != ":9090" {
		t.Fatalf("addr = %q", result.App.Server.Addr)
	}
}

func TestLoadMissingEnv(t *testing.T) {
	root := t.TempDir()
	writeConfig(t, root, "app.json", `{"server":{"addr":"${MISSING_ENV}"}}`)

	_, err := Load(Options{RootDir: root})
	if err == nil || !strings.Contains(err.Error(), "MISSING_ENV") {
		t.Fatalf("err = %v", err)
	}
}

func TestLoadStrictUnknownFile(t *testing.T) {
	root := t.TempDir()
	writeConfig(t, root, "app.json", `{}`)
	writeConfig(t, root, "extra.json", `{}`)

	if _, err := Load(Options{RootDir: root}); err != nil {
		t.Fatalf("non-strict: %v", err)
	}
	if _, err := Load(Options{RootDir: root, Strict: true}); err == nil || !strings.Contains(err.Error(), "extra.json") {
		t.Fatalf("strict err = %v", err)
	}
}

func TestLoadStrictUnknownAppField(t *testing.T) {
	root := t.TempDir()
	writeConfig(t, root, "app.json", `{"server":{"addr":":1","unknown":true}}`)

	if _, err := Load(Options{RootDir: root}); err != nil {
		t.Fatalf("non-strict: %v", err)
	}
	if _, err := Load(Options{RootDir: root, Strict: true}); err == nil {
		t.Fatal("strict should reject unknown app field")
	}
}

func TestWriteTemplates(t *testing.T) {
	dir := t.TempDir()
	if err := WriteTemplates(dir, false); err != nil {
		t.Fatal(err)
	}
	app, err := os.ReadFile(filepath.Join(dir, "app.json"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(app), `"addr"`) {
		t.Fatalf("app template = %s", app)
	}
	if _, err := os.Stat(filepath.Join(dir, "routes.json")); err != nil {
		t.Fatal(err)
	}
	if err := WriteTemplates(dir, false); err == nil {
		t.Fatal("existing files should not be overwritten")
	}
	if err := WriteTemplates(dir, true); err != nil {
		t.Fatal(err)
	}
}

func TestLoadMalformedJSON(t *testing.T) {
	root := t.TempDir()
	writeConfig(t, root, "app.json", `{"server":`)

	_, err := Load(Options{RootDir: root})
	if err == nil || !strings.Contains(err.Error(), "app.json") {
		t.Fatalf("err = %v", err)
	}
}

func TestLoadPreloadedConfig(t *testing.T) {
	root := t.TempDir()
	cfg := &core.Config{}
	cfg.Set(map[string]any{
		"app": map[string]any{
			"server": map[string]any{"addr": ":9999"},
		},
		"routes": map[string]any{
			"routes": []any{map[string]any{"method": "GET", "path": "/ping", "handler": "ping"}},
		},
	})

	result, err := Load(Options{RootDir: root, Config: cfg})
	if err != nil {
		t.Fatal(err)
	}
	if result.Config != cfg {
		t.Fatal("preloaded config not returned")
	}
	if result.App.Server.Addr != ":9999" || len(result.Routes.Routes) != 1 {
		t.Fatalf("preloaded app/routes = %+v %+v", result.App, result.Routes)
	}
	if result.ConfigDir != "" {
		t.Fatalf("config dir = %q", result.ConfigDir)
	}
}
