// +----------------------------------------------------------------------
// | darkerjoe [ TheNightGaveMeBlackEyes,ButIUseThemToSearchForLight ]
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Author: darkerjoe <xujoehall@gmail.com> | <gzxuchao@163.com>
// +----------------------------------------------------------------------
// | Description: Upload naming, completion error and cleanup edge tests
// +----------------------------------------------------------------------
package upload

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/darkerjoe/liongo/core"
	"github.com/darkerjoe/liongo/internal/filesystem/local"
)

func TestSaveUploadHashAndNameEdges(t *testing.T) {
	fs, err := local.New(map[string]any{"root": t.TempDir()})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := SaveUpload(nil, nil, core.UploadOptions{}); !errors.Is(err, core.ErrInvalidPath) {
		t.Fatalf("nil inputs error=%v", err)
	}
	info, err := SaveUpload(fs, uploadHeader(t, "hash.txt", []byte("hash-content")), core.UploadOptions{
		Dir: "files", Naming: "{hash:sha256}{ext}",
	})
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasSuffix(info.Path, ".txt") || len(strings.TrimSuffix(strings.TrimPrefix(info.Path, "files/"), ".txt")) != 32 {
		t.Fatalf("hash naming path=%q", info.Path)
	}
	info, err = SaveUpload(fs, uploadHeader(t, "name.txt", []byte("named")), core.UploadOptions{
		Dir: "files", Name: "override.txt",
	})
	if err != nil || info.Path != "files/override.txt" {
		t.Fatalf("name override info=%+v err=%v", info, err)
	}
	if _, err := SaveUpload(fs, uploadHeader(t, "bad.txt", []byte("bad")), core.UploadOptions{
		Dir: "files", Name: "../escape",
	}); !errors.Is(err, core.ErrInvalidPath) {
		t.Fatalf("invalid name error=%v", err)
	}
}

func TestChunkedCompletionAndCleanupEdges(t *testing.T) {
	manager, fs := newConcreteManager(t)
	ctx := context.Background()
	if _, err := manager.Complete(ctx, "not-a-uuid"); !errors.Is(err, core.ErrUploadNotFound) {
		t.Fatalf("invalid session complete error=%v", err)
	}

	badHash, err := manager.Init(ctx, core.InitUpload{Dir: "media", Filename: "bad.txt", TotalSize: 4, ChunkSize: 4, SHA256: "deadbeef"})
	if err != nil {
		t.Fatal(err)
	}
	if err := manager.PutChunk(ctx, badHash.ID, 0, strings.NewReader("abcd"), 4, ""); err != nil {
		t.Fatal(err)
	}
	if _, err := manager.Complete(ctx, badHash.ID); !errors.Is(err, core.ErrChunkMismatch) {
		t.Fatalf("hash mismatch complete error=%v", err)
	}

	badNaming, err := manager.Init(ctx, core.InitUpload{Dir: "media", Filename: "bad.txt", Naming: "{unknown}{ext}", TotalSize: 4, ChunkSize: 4})
	if err != nil {
		t.Fatal(err)
	}
	if err := manager.PutChunk(ctx, badNaming.ID, 0, strings.NewReader("abcd"), 4, ""); err != nil {
		t.Fatal(err)
	}
	if _, err := manager.Complete(ctx, badNaming.ID); err == nil {
		t.Fatal("unknown naming token should fail")
	}

	expired, err := manager.Init(ctx, core.InitUpload{Dir: "media", Filename: "old.txt", TotalSize: 4, ChunkSize: 4})
	if err != nil {
		t.Fatal(err)
	}
	manager.now = func() time.Time { return time.Now().Add(48 * time.Hour) }
	if _, err := manager.Complete(ctx, expired.ID); !errors.Is(err, core.ErrUploadExpired) {
		t.Fatalf("expired complete error=%v", err)
	}
	if err := manager.PutChunk(ctx, expired.ID, 0, strings.NewReader("abcd"), 4, ""); !errors.Is(err, core.ErrUploadExpired) {
		t.Fatalf("expired chunk error=%v", err)
	}
	if _, err := manager.Status(ctx, expired.ID); !errors.Is(err, core.ErrUploadExpired) {
		t.Fatalf("expired status error=%v", err)
	}

	if err := fs.MkdirAll(".uploads/corrupt", 0o755); err != nil {
		t.Fatal(err)
	}
	if err := fs.WriteFile(".uploads/corrupt/meta.json", []byte("{"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := fs.WriteFile(".uploads/loose.txt", []byte("loose"), 0o644); err != nil {
		t.Fatal(err)
	}
	removed, err := manager.Cleanup(ctx)
	if err != nil || removed == 0 {
		t.Fatalf("cleanup removed=%d err=%v", removed, err)
	}
	if ok, err := fs.Exists(".uploads/corrupt/meta.json"); err != nil || !ok {
		t.Fatalf("corrupt session should be kept ok=%v err=%v", ok, err)
	}
	if ok, err := fs.Exists(".uploads/loose.txt"); err != nil || !ok {
		t.Fatalf("loose file should be kept ok=%v err=%v", ok, err)
	}
}
