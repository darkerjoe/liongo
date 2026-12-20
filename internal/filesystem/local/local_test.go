// +----------------------------------------------------------------------
// | darkerjoe [ TheNightGaveMeBlackEyes,ButIUseThemToSearchForLight ]
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Author: darkerjoe <xujoehall@gmail.com> | <gzxuchao@163.com>
// +----------------------------------------------------------------------
// | Description: 单元测试：local_test.go
// +----------------------------------------------------------------------

package local

import (
	"bytes"
	"errors"
	"mime/multipart"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/darkerjoe/liongo/v8/core"
	fupload "github.com/darkerjoe/liongo/v8/internal/filesystem/upload"
)

func newLocal(t *testing.T) (core.FileSystem, string) {
	t.Helper()
	root := t.TempDir()
	fs, err := New(map[string]any{"root": root, "base_url": "/files", "public": true})
	if err != nil {
		t.Fatal(err)
	}
	return fs, root
}

func TestLocalCRUD(t *testing.T) {
	fs, root := newLocal(t)
	if err := fs.MkdirAll("a/b", 0o755); err != nil {
		t.Fatal(err)
	}
	if err := fs.WriteFile("a/b/hello.txt", []byte("hello"), 0o644); err != nil {
		t.Fatal(err)
	}
	data, err := fs.ReadFile("a/b/hello.txt")
	if err != nil || string(data) != "hello" {
		t.Fatalf("read = %q, %v", data, err)
	}
	if ok, err := fs.Exists("a/b/hello.txt"); err != nil || !ok {
		t.Fatalf("exists = %v, %v", ok, err)
	}
	if err := fs.Rename("a/b/hello.txt", "a/b/world.txt"); err != nil {
		t.Fatal(err)
	}
	if ok, _ := fs.Exists("a/b/hello.txt"); ok {
		t.Fatal("old path still exists")
	}
	if err := fs.Copy("a/b/world.txt", "a/b/copy.txt"); err != nil {
		t.Fatal(err)
	}
	entries, err := fs.ReadDir("a/b")
	if err != nil || len(entries) != 2 {
		t.Fatalf("entries = %v, %v", entries, err)
	}
	if err := fs.RemoveAll("a/b"); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(root, "a/b")); !os.IsNotExist(err) {
		t.Fatalf("remove all: %v", err)
	}
}

func TestLocalPathTraversal(t *testing.T) {
	fs, _ := newLocal(t)
	for _, name := range []string{"../outside", "/etc/passwd", `a\b`, "a/../b"} {
		if _, err := fs.ReadFile(name); !errors.Is(err, core.ErrInvalidPath) {
			t.Errorf("%q err = %v", name, err)
		}
	}
}

func TestLocalPutAndURL(t *testing.T) {
	fs, _ := newLocal(t)
	info, err := fs.Put("a.txt", strings.NewReader("hello"))
	if err != nil {
		t.Fatal(err)
	}
	if info.Size != 5 {
		t.Fatalf("size = %d", info.Size)
	}
	if _, err := fs.Put("a.txt", strings.NewReader("again")); !errors.Is(err, core.ErrExist) {
		t.Fatalf("err = %v", err)
	}
	if _, err := fs.Put("a.txt", strings.NewReader("again"), core.WithOverwrite()); err != nil {
		t.Fatal(err)
	}
	urlFS, ok := fs.(core.URLFileSystem)
	if !ok {
		t.Fatal("local should implement URLFileSystem")
	}
	got, err := urlFS.URL("a.txt")
	if err != nil || got != "/files/a.txt" {
		t.Fatalf("url = %q, %v", got, err)
	}
	if _, err := urlFS.TemporaryURL("a.txt", 0); !errors.Is(err, core.ErrUnsupported) {
		t.Fatalf("temporary url err = %v", err)
	}
}

func TestLocalUploadDefaults(t *testing.T) {
	root := t.TempDir()
	fs, err := New(map[string]any{
		"root":            root,
		"max_upload_size": int64(2048),
		"upload": map[string]any{
			"dir":      "media",
			"max_size": int64(1024),
			"naming":   "{uuid}{ext}",
			"timezone": "UTC",
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	provider, ok := fs.(core.UploadDefaultsProvider)
	if !ok {
		t.Fatal("local should implement UploadDefaultsProvider")
	}
	defaults := provider.UploadDefaults()
	if defaults.Dir != "media" || defaults.MaxSize != 1024 || defaults.Naming != "{uuid}{ext}" || defaults.Timezone != "UTC" {
		t.Fatalf("defaults = %+v", defaults)
	}
	limiter, ok := fs.(core.UploadLimiter)
	if !ok || limiter.MaxUploadSize() != 2048 {
		t.Fatalf("limiter = %v", limiter)
	}
}

func uploadHeader(t *testing.T, name string, data []byte) *multipart.FileHeader {
	t.Helper()
	var buffer bytes.Buffer
	writer := multipart.NewWriter(&buffer)
	part, err := writer.CreateFormFile("file", name)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := part.Write(data); err != nil {
		t.Fatal(err)
	}
	if err := writer.Close(); err != nil {
		t.Fatal(err)
	}
	reader := multipart.NewReader(&buffer, writer.Boundary())
	form, err := reader.ReadForm(1 << 20)
	if err != nil {
		t.Fatal(err)
	}
	return form.File["file"][0]
}

func TestLocalUpload(t *testing.T) {
	fs, _ := newLocal(t)
	header := uploadHeader(t, "hello.txt", []byte("hello"))
	info, err := fupload.SaveUpload(fs, header, core.UploadOptions{
		Dir:        "uploads",
		Naming:     "{date:2006/01/02}/{uuid}{ext}",
		MaxSize:    1024,
		AllowedExt: []string{"txt"},
	})
	if err != nil {
		t.Fatal(err)
	}
	if info.Metadata["original_name"] != "hello.txt" {
		t.Fatalf("metadata = %v", info.Metadata)
	}
	if !strings.HasSuffix(info.Path, ".txt") {
		t.Fatalf("path = %s", info.Path)
	}
	if ok, _ := fs.Exists(info.Path); !ok {
		t.Fatal("uploaded file missing")
	}
}

func TestLocalChunkedConfig(t *testing.T) {
	root := t.TempDir()
	fs, err := New(map[string]any{
		"root": root,
		"chunked": map[string]any{
			"enabled":        false,
			"chunk_size":     int64(1024),
			"max_chunks":     8,
			"max_total_size": int64(4096),
			"session_ttl":    "2h",
			"checksum":       "sha256",
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	provider, ok := fs.(core.ChunkedConfigProvider)
	if !ok {
		t.Fatal("local should implement ChunkedConfigProvider")
	}
	cfg := provider.ChunkedConfig()
	if cfg.Enabled || cfg.ChunkSize != 1024 || cfg.MaxChunks != 8 || cfg.MaxTotalSize != 4096 || cfg.Checksum != "sha256" {
		t.Fatalf("chunked config = %+v", cfg)
	}
}

func TestLocalUploadTooLarge(t *testing.T) {
	fs, _ := newLocal(t)
	header := uploadHeader(t, "hello.txt", []byte("hello"))
	_, err := fupload.SaveUpload(fs, header, core.UploadOptions{MaxSize: 2})
	if !errors.Is(err, core.ErrTooLarge) {
		t.Fatalf("err = %v", err)
	}
}
