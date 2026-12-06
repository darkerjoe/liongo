package config

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/darkerjoe/liongo/core"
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
