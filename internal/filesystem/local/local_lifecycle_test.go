// +----------------------------------------------------------------------
// | darkerjoe [ TheNightGaveMeBlackEyes,ButIUseThemToSearchForLight ]
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Author: darkerjoe <xujoehall@gmail.com> | <gzxuchao@163.com>
// +----------------------------------------------------------------------
// | Description: Local file lifecycle, walk and config validation tests
// +----------------------------------------------------------------------
package local

import (
	"errors"
	"io"
	"io/fs"
	"strings"
	"testing"

	"github.com/darkerjoe/liongo/core"
)

func TestLocalFileLifecycle(t *testing.T) {
	wrapped, _ := newLocal(t)
	localFS, ok := wrapped.(*Local)
	if !ok {
		t.Fatal("newLocal should return *Local")
	}
	file, err := localFS.Create("nested/created.txt")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := file.Write([]byte("hello")); err != nil {
		t.Fatal(err)
	}
	if _, err := file.Seek(0, io.SeekStart); err != nil {
		t.Fatal(err)
	}
	info, err := file.Stat()
	if err != nil || info.Size != 5 || info.Path != "nested/created.txt" {
		t.Fatalf("stat=%+v err=%v", info, err)
	}
	if err := file.Discard(); err != nil {
		t.Fatal(err)
	}
	if err := file.Discard(); err != nil {
		t.Fatalf("second discard error=%v", err)
	}
	if err := file.Close(); err != nil {
		t.Fatalf("close after discard error=%v", err)
	}
	if ok, err := localFS.Exists("nested/created.txt"); err != nil || ok {
		t.Fatalf("discarded file exists=%v err=%v", ok, err)
	}

	if err := localFS.WriteFile("keep.txt", []byte("keep"), 0); err != nil {
		t.Fatal(err)
	}
	opened, err := localFS.Open("keep.txt")
	if err != nil {
		t.Fatal(err)
	}
	data, err := io.ReadAll(opened)
	if err != nil || string(data) != "keep" {
		t.Fatalf("read=%q err=%v", data, err)
	}
	if err := opened.Close(); err != nil {
		t.Fatal(err)
	}
	if err := opened.Close(); err != nil {
		t.Fatalf("second close error=%v", err)
	}

	durations := localFS.DrainFileSystemDurations()
	if len(durations) == 0 {
		t.Fatal("expected recorded operation durations")
	}
	if second := localFS.DrainFileSystemDurations(); len(second) != 0 {
		t.Fatalf("durations not drained: %v", second)
	}
}

func TestLocalWalkAndPathErrors(t *testing.T) {
	wrapped, _ := newLocal(t)
	if err := wrapped.WriteFile("tree/a.txt", []byte("a"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := wrapped.WriteFile("tree/sub/b.txt", []byte("b"), 0o644); err != nil {
		t.Fatal(err)
	}
	seen := map[string]bool{}
	if err := wrapped.Walk("tree", func(name string, _ fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		seen[name] = true
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	if !seen["tree/a.txt"] || !seen["tree/sub/b.txt"] {
		t.Fatalf("walked entries=%v", seen)
	}
	walkErr := wrapped.Walk("missing-tree", func(_ string, _ fs.DirEntry, err error) error {
		return err
	})
	if walkErr == nil {
		t.Fatal("walking a missing tree should return its error")
	}
	if err := wrapped.Walk("../escape", func(string, fs.DirEntry, error) error { return nil }); !errors.Is(err, core.ErrInvalidPath) {
		t.Fatalf("invalid walk root error=%v", err)
	}

	if _, err := wrapped.Create("../escape"); !errors.Is(err, core.ErrInvalidPath) {
		t.Fatalf("create error=%v", err)
	}
	if _, err := wrapped.Open("missing.txt"); err == nil {
		t.Fatal("opening a missing file should fail")
	}
	if err := wrapped.WriteFile("../escape", []byte("x"), 0o644); !errors.Is(err, core.ErrInvalidPath) {
		t.Fatalf("write error=%v", err)
	}
	if _, err := wrapped.Stat("missing.txt"); err == nil {
		t.Fatal("stat missing should fail")
	}
	if err := wrapped.Remove("."); !errors.Is(err, core.ErrInvalidPath) {
		t.Fatalf("remove root error=%v", err)
	}
	if err := wrapped.RemoveAll("."); !errors.Is(err, core.ErrInvalidPath) {
		t.Fatalf("remove all root error=%v", err)
	}
	if err := wrapped.Remove("missing.txt"); err == nil {
		t.Fatal("remove missing should fail")
	}
	if err := wrapped.Rename("keep.txt", "../escape"); !errors.Is(err, core.ErrInvalidPath) {
		t.Fatalf("rename error=%v", err)
	}
	if err := wrapped.MkdirAll("../escape", 0o755); !errors.Is(err, core.ErrInvalidPath) {
		t.Fatalf("mkdir error=%v", err)
	}
	if _, err := wrapped.ReadDir("missing-dir"); err == nil {
		t.Fatal("read missing dir should fail")
	}
	if _, err := wrapped.ReadDir("../escape"); !errors.Is(err, core.ErrInvalidPath) {
		t.Fatalf("read invalid dir error=%v", err)
	}
	// Reading an existing directory without a perm argument exercises the
	// default-permission branch of MkdirAll.
	if err := wrapped.MkdirAll("new-dir", 0); err != nil {
		t.Fatal(err)
	}
	if _, err := wrapped.Stat("new-dir"); err != nil {
		t.Fatalf("mkdir default perm error=%v", err)
	}
}

func TestLocalNewValidation(t *testing.T) {
	if _, err := New(map[string]any{"root": t.TempDir(), "perm": "999"}); err == nil || !strings.Contains(err.Error(), "invalid perm") {
		t.Fatalf("invalid perm error=%v", err)
	}
	if _, err := New(map[string]any{"root": t.TempDir(), "chunked": map[string]any{"session_ttl": "not-a-duration"}}); err == nil || !strings.Contains(err.Error(), "invalid chunked.session_ttl") {
		t.Fatalf("invalid ttl error=%v", err)
	}
}
