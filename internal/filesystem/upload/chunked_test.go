package upload_test

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/darkerjoe/liongo/core"
	"github.com/darkerjoe/liongo/internal/filesystem/local"
	"github.com/darkerjoe/liongo/internal/filesystem/upload"
)

func newManager(t *testing.T) (core.UploadManager, core.FileSystem) {
	t.Helper()
	fs, err := local.New(map[string]any{
		"root": t.TempDir(),
		"chunked": map[string]any{
			"enabled":        true,
			"chunk_size":     int64(4),
			"max_chunks":     10,
			"max_total_size": int64(1024),
			"session_ttl":    "1h",
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	manager, err := upload.NewManager(fs)
	if err != nil {
		t.Fatal(err)
	}
	return manager, fs
}

func sha(data []byte) string {
	sum := sha256.Sum256(data)
	return hex.EncodeToString(sum[:])
}

func TestChunkedUploadComplete(t *testing.T) {
	manager, fs := newManager(t)
	data := []byte("hello chunked world")
	session, err := manager.Init(context.Background(), core.InitUpload{
		Dir:       "media",
		Filename:  "hello.txt",
		Naming:    "{uuid}{ext}",
		TotalSize: int64(len(data)),
		ChunkSize: 4,
		SHA256:    sha(data),
	})
	if err != nil {
		t.Fatal(err)
	}
	status, err := manager.Status(context.Background(), session.ID)
	if err != nil {
		t.Fatal(err)
	}
	if len(status.Uploaded) != 0 {
		t.Fatalf("uploaded = %v", status.Uploaded)
	}
	for index := 0; index < session.TotalChunks; index++ {
		start := index * 4
		end := start + 4
		if end > len(data) {
			end = len(data)
		}
		chunk := data[start:end]
		if err := manager.PutChunk(context.Background(), session.ID, index, strings.NewReader(string(chunk)), int64(len(chunk)), sha(chunk)); err != nil {
			t.Fatalf("chunk %d: %v", index, err)
		}
	}
	status, err = manager.Status(context.Background(), session.ID)
	if err != nil {
		t.Fatal(err)
	}
	if len(status.Uploaded) != session.TotalChunks || status.Received != int64(len(data)) {
		t.Fatalf("status = %+v", status)
	}
	info, err := manager.Complete(context.Background(), session.ID)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasSuffix(info.Path, ".txt") || info.Metadata["original_name"] != "hello.txt" {
		t.Fatalf("info = %+v", info)
	}
	got, err := fs.ReadFile(info.Path)
	if err != nil || string(got) != string(data) {
		t.Fatalf("data = %q, err = %v", got, err)
	}
	if _, err := manager.Status(context.Background(), session.ID); !errors.Is(err, core.ErrUploadNotFound) {
		t.Fatalf("status after complete = %v", err)
	}
}

func TestChunkedUploadResumeAndAbort(t *testing.T) {
	manager, _ := newManager(t)
	data := []byte("abcdefgh")
	session, err := manager.Init(context.Background(), core.InitUpload{
		Dir:       "media",
		Filename:  "a.bin",
		TotalSize: int64(len(data)),
		ChunkSize: 4,
	})
	if err != nil {
		t.Fatal(err)
	}
	if err := manager.PutChunk(context.Background(), session.ID, 0, strings.NewReader("abcd"), 4, ""); err != nil {
		t.Fatal(err)
	}
	status, err := manager.Status(context.Background(), session.ID)
	if err != nil || len(status.Uploaded) != 1 || status.Uploaded[0] != 0 {
		t.Fatalf("status = %+v, err = %v", status, err)
	}
	if err := manager.Abort(context.Background(), session.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := manager.Status(context.Background(), session.ID); !errors.Is(err, core.ErrUploadNotFound) {
		t.Fatalf("status after abort = %v", err)
	}
}

func TestChunkedUploadChecksumMismatch(t *testing.T) {
	manager, _ := newManager(t)
	session, err := manager.Init(context.Background(), core.InitUpload{
		Dir:       "media",
		Filename:  "a.txt",
		TotalSize: 4,
		ChunkSize: 4,
	})
	if err != nil {
		t.Fatal(err)
	}
	err = manager.PutChunk(context.Background(), session.ID, 0, strings.NewReader("abcd"), 4, "deadbeef")
	if !errors.Is(err, core.ErrChunkMismatch) {
		t.Fatalf("err = %v", err)
	}
}

func TestChunkedUploadErrors(t *testing.T) {
	manager, _ := newManager(t)
	if _, err := manager.Init(context.Background(), core.InitUpload{
		Dir:       "media",
		Filename:  "big.bin",
		TotalSize: 2048,
		ChunkSize: 4,
	}); !errors.Is(err, core.ErrTooLarge) {
		t.Fatalf("too large err = %v", err)
	}
	session, err := manager.Init(context.Background(), core.InitUpload{
		Dir:       "media",
		Filename:  "a.txt",
		TotalSize: 4,
		ChunkSize: 4,
	})
	if err != nil {
		t.Fatal(err)
	}
	if err := manager.PutChunk(context.Background(), session.ID, 1, strings.NewReader("x"), 1, ""); err == nil {
		t.Fatal("expected index error")
	}
	if _, err := manager.Complete(context.Background(), session.ID); !errors.Is(err, core.ErrUploadIncomplete) {
		t.Fatalf("complete err = %v", err)
	}
}

func TestChunkedCleanupExpired(t *testing.T) {
	fs, err := local.New(map[string]any{
		"root": t.TempDir(),
		"chunked": map[string]any{
			"enabled":        true,
			"chunk_size":     int64(4),
			"max_chunks":     10,
			"max_total_size": int64(1024),
			"session_ttl":    "1ms",
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	manager, err := upload.NewManager(fs)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := manager.Init(context.Background(), core.InitUpload{
		Dir: "media", Filename: "a.txt", TotalSize: 4, ChunkSize: 4,
	}); err != nil {
		t.Fatal(err)
	}
	time.Sleep(5 * time.Millisecond)
	removed, err := manager.Cleanup(context.Background())
	if err != nil || removed != 1 {
		t.Fatalf("removed = %d, err = %v", removed, err)
	}
}
