package liongo

import (
	"os"
	"path/filepath"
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

func newTestAppWithOptions(t *testing.T, opts Options) *App {
	t.Helper()
	if opts.Table == nil {
		opts.APIUseRoute = true
	}
	app, err := New(opts)
	if err != nil {
		t.Fatal(err)
	}
	return app
}
