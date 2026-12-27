// +----------------------------------------------------------------------
// | darkerjoe [ TheNightGaveMeBlackEyes,ButIUseThemToSearchForLight ]
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Author: darkerjoe <xujoehall@gmail.com> | <gzxuchao@163.com>
// +----------------------------------------------------------------------
// | Description: Chunked upload native multipart and validation tests
// +----------------------------------------------------------------------
package upload

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"sort"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/darkerjoe/liongo/core"
	"github.com/darkerjoe/liongo/internal/filesystem/local"
)

type fakeNativeFS struct {
	core.FileSystem
	mu          sync.Mutex
	next        int
	parts       map[string]map[int][]byte
	initErr     error
	putErr      error
	listErr     error
	completeErr error
	abortErr    error
	aborted     int
}

func newFakeNativeFS(t *testing.T) (*fakeNativeFS, *local.Local) {
	t.Helper()
	localFS, err := local.New(map[string]any{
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
	return &fakeNativeFS{FileSystem: localFS, parts: make(map[string]map[int][]byte)}, localFS.(*local.Local)
}

func (f *fakeNativeFS) InitMultipart(context.Context, string) (string, error) {
	if f.initErr != nil {
		return "", f.initErr
	}
	f.mu.Lock()
	defer f.mu.Unlock()
	f.next++
	id := fmt.Sprintf("native-%d", f.next)
	f.parts[id] = make(map[int][]byte)
	return id, nil
}

func (f *fakeNativeFS) PutPart(_ context.Context, uploadID, _ string, index int, r io.Reader, size int64) (string, error) {
	if f.putErr != nil {
		return "", f.putErr
	}
	data, err := io.ReadAll(r)
	if err != nil {
		return "", err
	}
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.parts[uploadID] == nil {
		f.parts[uploadID] = make(map[int][]byte)
	}
	f.parts[uploadID][index] = data
	sum := sha256.Sum256(data)
	return hex.EncodeToString(sum[:]), nil
}

func (f *fakeNativeFS) ListParts(_ context.Context, uploadID, _ string) ([]core.MultipartPart, error) {
	if f.listErr != nil {
		return nil, f.listErr
	}
	f.mu.Lock()
	defer f.mu.Unlock()
	indexes := make([]int, 0, len(f.parts[uploadID]))
	for index := range f.parts[uploadID] {
		indexes = append(indexes, index)
	}
	sort.Ints(indexes)
	out := make([]core.MultipartPart, 0, len(indexes))
	for _, index := range indexes {
		data := f.parts[uploadID][index]
		sum := sha256.Sum256(data)
		out = append(out, core.MultipartPart{Index: index, Size: int64(len(data)), ETag: hex.EncodeToString(sum[:])})
	}
	return out, nil
}

func (f *fakeNativeFS) CompleteMultipart(_ context.Context, uploadID, key string, _ []core.MultipartPart) (*core.FileInfo, error) {
	if f.completeErr != nil {
		return nil, f.completeErr
	}
	f.mu.Lock()
	indexes := make([]int, 0, len(f.parts[uploadID]))
	for index := range f.parts[uploadID] {
		indexes = append(indexes, index)
	}
	sort.Ints(indexes)
	var buffer bytes.Buffer
	for _, index := range indexes {
		buffer.Write(f.parts[uploadID][index])
	}
	delete(f.parts, uploadID)
	f.mu.Unlock()
	return f.FileSystem.Put(key, bytes.NewReader(buffer.Bytes()), core.WithOverwrite())
}

func (f *fakeNativeFS) AbortMultipart(_ context.Context, uploadID, _ string) error {
	if f.abortErr != nil {
		return f.abortErr
	}
	f.mu.Lock()
	defer f.mu.Unlock()
	delete(f.parts, uploadID)
	f.aborted++
	return nil
}

func newConcreteManager(t *testing.T) (*Manager, core.FileSystem) {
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
	manager, err := NewManager(fs)
	if err != nil {
		t.Fatal(err)
	}
	return manager, fs
}

func nativeManager(t *testing.T) (*Manager, *fakeNativeFS, *local.Local) {
	t.Helper()
	native, _ := newFakeNativeFS(t)
	manager, err := NewManager(native)
	if err != nil {
		t.Fatal(err)
	}
	localFS := native.FileSystem.(*local.Local)
	return manager, native, localFS
}

func TestManagerConfigValidation(t *testing.T) {
	base := core.ChunkedConfig{Enabled: true, TempDir: ".uploads", ChunkSize: 4, MaxChunks: 10, MaxTotalSize: 1024}
	if _, err := NewManagerWithConfig(nil, base, core.UploadDefaults{}); !errors.Is(err, core.ErrInvalidPath) {
		t.Fatalf("nil fs error=%v", err)
	}
	disabled := base
	disabled.Enabled = false
	localFS, err := local.New(map[string]any{"root": t.TempDir()})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := NewManagerWithConfig(localFS, disabled, core.UploadDefaults{}); !errors.Is(err, core.ErrUnsupported) {
		t.Fatalf("disabled error=%v", err)
	}
	invalidTemp := base
	invalidTemp.TempDir = "../escape"
	if _, err := NewManagerWithConfig(localFS, invalidTemp, core.UploadDefaults{}); err == nil {
		t.Fatal("invalid temp dir should fail")
	}
	invalidLimits := base
	invalidLimits.ChunkSize = 0
	if _, err := NewManagerWithConfig(localFS, invalidLimits, core.UploadDefaults{}); err == nil {
		t.Fatal("invalid limits should fail")
	}
	badChecksum := base
	badChecksum.Checksum = "md5"
	if _, err := NewManagerWithConfig(localFS, badChecksum, core.UploadDefaults{}); err == nil {
		t.Fatal("unsupported checksum should fail")
	}
	manager, err := NewManagerWithConfig(localFS, core.ChunkedConfig{Enabled: true, TempDir: ".uploads", ChunkSize: 4, MaxChunks: 10, MaxTotalSize: 1024}, core.UploadDefaults{})
	if err != nil || manager == nil {
		t.Fatalf("default manager=%v err=%v", manager, err)
	}
}

func TestNativeMultipartUpload(t *testing.T) {
	manager, native, localFS := nativeManager(t)
	data := []byte("hello native world")
	session, err := manager.Init(context.Background(), core.InitUpload{
		Dir: "media", Filename: "native.txt", Naming: "native.txt",
		TotalSize: int64(len(data)), ChunkSize: 4, SHA256: hashBytes(data),
	})
	if err != nil {
		t.Fatal(err)
	}
	status, err := manager.Status(context.Background(), session.ID)
	if err != nil || len(status.Uploaded) != 0 {
		t.Fatalf("initial status=%+v err=%v", status, err)
	}
	for index := 0; index < session.TotalChunks; index++ {
		start := index * 4
		end := start + 4
		if end > len(data) {
			end = len(data)
		}
		chunk := data[start:end]
		if index == 0 {
			if err := manager.PutChunk(context.Background(), session.ID, index, strings.NewReader(string(chunk)), int64(len(chunk)), "deadbeef"); !errors.Is(err, core.ErrChunkMismatch) {
				t.Fatalf("native checksum mismatch=%v", err)
			}
		}
		if err := manager.PutChunk(context.Background(), session.ID, index, strings.NewReader(string(chunk)), int64(len(chunk)), hashBytes(chunk)); err != nil {
			t.Fatalf("chunk %d: %v", index, err)
		}
	}
	status, err = manager.Status(context.Background(), session.ID)
	if err != nil || len(status.Uploaded) != session.TotalChunks || status.Received != int64(len(data)) {
		t.Fatalf("status=%+v err=%v", status, err)
	}
	info, err := manager.Complete(context.Background(), session.ID)
	if err != nil {
		t.Fatal(err)
	}
	if info.Metadata["original_name"] != "native.txt" {
		t.Fatalf("metadata=%v", info.Metadata)
	}
	got, err := localFS.ReadFile(info.Path)
	if err != nil || !bytes.Equal(got, data) {
		t.Fatalf("stored=%q err=%v", got, err)
	}
	if native.aborted != 0 {
		t.Fatalf("successful complete should not abort, aborted=%d", native.aborted)
	}
}

func TestNativeMultipartErrorPaths(t *testing.T) {
	manager, native, _ := nativeManager(t)
	ctx := context.Background()
	if _, err := manager.Init(ctx, core.InitUpload{Dir: "media", Filename: "x.txt", Naming: "x.txt", TotalSize: 4, ChunkSize: 4}); err != nil {
		t.Fatal(err)
	}
	if err := native.FileSystem.WriteFile("media/x.txt", []byte("exists"), 0o644); err != nil {
		t.Fatal(err)
	}
	// A second init to the same final key fails before multipart setup.
	if _, err := manager.Init(ctx, core.InitUpload{Dir: "media", Filename: "x.txt", Naming: "x.txt", TotalSize: 4, ChunkSize: 4}); !errors.Is(err, core.ErrExist) {
		t.Fatalf("existing final key error=%v", err)
	}
	native.initErr = errors.New("init multipart failed")
	if _, err := manager.Init(ctx, core.InitUpload{Dir: "media", Filename: "y.txt", Naming: "y.txt", TotalSize: 4, ChunkSize: 4}); err == nil {
		t.Fatal("init multipart error should surface")
	}
	native.initErr = nil

	session, err := manager.Init(ctx, core.InitUpload{Dir: "media", Filename: "z.txt", Naming: "z.txt", TotalSize: 4, ChunkSize: 4, SHA256: "bad-hash"})
	if err != nil {
		t.Fatal(err)
	}
	native.putErr = errors.New("put part failed")
	if err := manager.PutChunk(ctx, session.ID, 0, strings.NewReader("abcd"), 4, ""); err == nil {
		t.Fatal("put part error should surface")
	}
	native.putErr = nil
	if err := manager.PutChunk(ctx, session.ID, 0, strings.NewReader("abc"), 4, ""); err == nil {
		t.Fatal("native short chunk should fail")
	}
	if err := manager.PutChunk(ctx, session.ID, 0, strings.NewReader("abcd"), 4, ""); err != nil {
		t.Fatal(err)
	}
	native.listErr = errors.New("list parts failed")
	if _, err := manager.Status(ctx, session.ID); err == nil {
		t.Fatal("list parts error should surface")
	}
	if _, err := manager.Complete(ctx, session.ID); err == nil {
		t.Fatal("complete with list error should fail")
	}
	native.listErr = nil
	if _, err := manager.Complete(ctx, session.ID); !errors.Is(err, core.ErrChunkMismatch) {
		t.Fatalf("complete hash mismatch error=%v", err)
	}
	native.abortErr = errors.New("abort failed")
	if err := manager.Abort(ctx, session.ID); err == nil {
		t.Fatal("abort error should surface")
	}
	native.abortErr = nil

	native.completeErr = errors.New("complete failed")
	session2, err := manager.Init(ctx, core.InitUpload{Dir: "media", Filename: "c.txt", Naming: "c.txt", TotalSize: 4, ChunkSize: 4})
	if err != nil {
		t.Fatal(err)
	}
	if err := manager.PutChunk(ctx, session2.ID, 0, strings.NewReader("abcd"), 4, ""); err != nil {
		t.Fatal(err)
	}
	if _, err := manager.Complete(ctx, session2.ID); err == nil {
		t.Fatal("complete error should surface")
	}
}

func TestInitAndChunkValidation(t *testing.T) {
	manager, _ := newConcreteManager(t)
	ctx := context.Background()
	if _, err := manager.Init(ctx, core.InitUpload{Dir: "media", Filename: "a.txt", TotalSize: 0, ChunkSize: 4}); !errors.Is(err, core.ErrTooLarge) {
		t.Fatalf("zero size error=%v", err)
	}
	if _, err := manager.Init(ctx, core.InitUpload{Dir: "../escape", Filename: "a.txt", TotalSize: 4, ChunkSize: 4}); !errors.Is(err, core.ErrInvalidPath) {
		t.Fatalf("invalid dir error=%v", err)
	}
	if _, err := manager.Init(ctx, core.InitUpload{Dir: "media", Filename: " ", TotalSize: 4, ChunkSize: 4}); !errors.Is(err, core.ErrInvalidPath) {
		t.Fatalf("blank filename error=%v", err)
	}
	if _, err := manager.Init(ctx, core.InitUpload{Dir: "media", Filename: "a.txt", Naming: "{original}", TotalSize: 4, ChunkSize: 4}); err == nil {
		t.Fatal("original token should be rejected")
	}
	if _, err := manager.Init(ctx, core.InitUpload{Dir: "media", Filename: "a.txt", TotalSize: 8, ChunkSize: 4, TotalChunks: 1}); err == nil {
		t.Fatal("mismatched total chunks should fail")
	}
	cancelled, cancel := context.WithCancel(ctx)
	cancel()
	if _, err := manager.Init(cancelled, core.InitUpload{Dir: "media", Filename: "a.txt", TotalSize: 4, ChunkSize: 4}); !errors.Is(err, context.Canceled) {
		t.Fatalf("cancelled init error=%v", err)
	}
	if err := manager.PutChunk(cancelled, "bad", 0, nil, 0, ""); !errors.Is(err, context.Canceled) {
		t.Fatalf("cancelled put error=%v", err)
	}
	if _, err := manager.Status(cancelled, "bad"); !errors.Is(err, context.Canceled) {
		t.Fatalf("cancelled status error=%v", err)
	}
	if _, err := manager.Complete(cancelled, "bad"); !errors.Is(err, context.Canceled) {
		t.Fatalf("cancelled complete error=%v", err)
	}
	if err := manager.Abort(cancelled, "bad"); !errors.Is(err, context.Canceled) {
		t.Fatalf("cancelled abort error=%v", err)
	}
	if _, err := manager.Cleanup(cancelled); !errors.Is(err, context.Canceled) {
		t.Fatalf("cancelled cleanup error=%v", err)
	}
	if err := manager.PutChunk(ctx, "not-a-uuid", 0, nil, 0, ""); !errors.Is(err, core.ErrUploadNotFound) {
		t.Fatalf("invalid session error=%v", err)
	}
}

func TestCompleteOverwriteAndCleanupEdges(t *testing.T) {
	manager, _ := newConcreteManager(t)
	ctx := context.Background()
	session, err := manager.Init(ctx, core.InitUpload{Dir: "media", Filename: "same.txt", Naming: "same.txt", TotalSize: 4, ChunkSize: 4})
	if err != nil {
		t.Fatal(err)
	}
	if err := manager.PutChunk(ctx, session.ID, 0, strings.NewReader("abcd"), 4, ""); err != nil {
		t.Fatal(err)
	}
	if _, err := manager.Complete(ctx, session.ID); err != nil {
		t.Fatal(err)
	}
	// The same final key now exists and must be rejected without overwrite.
	second, err := manager.Init(ctx, core.InitUpload{Dir: "media", Filename: "same.txt", Naming: "same.txt", TotalSize: 4, ChunkSize: 4})
	if err != nil {
		t.Fatal(err)
	}
	if err := manager.PutChunk(ctx, second.ID, 0, strings.NewReader("abcd"), 4, ""); err != nil {
		t.Fatal(err)
	}
	if _, err := manager.Complete(ctx, second.ID); !errors.Is(err, core.ErrExist) {
		t.Fatalf("existing target error=%v", err)
	}
	// A fresh manager has no temp directory and cleanup is a no-op.
	emptyManager, _ := newConcreteManager(t)
	if removed, err := emptyManager.Cleanup(ctx); err != nil || removed != 0 {
		t.Fatalf("empty cleanup removed=%d err=%v", removed, err)
	}

	// Corrupt session metadata is skipped and expired sessions are removed.
	expired, err := manager.Init(ctx, core.InitUpload{Dir: "media", Filename: "old.txt", TotalSize: 4, ChunkSize: 4})
	if err != nil {
		t.Fatal(err)
	}
	manager.now = func() time.Time { return time.Now().Add(48 * time.Hour) }
	if removed, err := manager.Cleanup(ctx); err != nil || removed == 0 {
		t.Fatalf("expired cleanup removed=%d err=%v", removed, err)
	}
	if _, err := manager.Status(ctx, expired.ID); !errors.Is(err, core.ErrUploadNotFound) {
		t.Fatalf("expired session status error=%v", err)
	}
}

func TestHashHelpers(t *testing.T) {
	if got := hashBytes([]byte("abc")); len(got) != 64 {
		t.Fatalf("hash=%q", got)
	}
	got, err := hashReader(strings.NewReader("abc"))
	if err != nil || got != hashBytes([]byte("abc")) {
		t.Fatalf("hashReader=%q err=%v", got, err)
	}
	if _, err := hashReader(failingUploadReader{}); err == nil {
		t.Fatal("hashReader read error should surface")
	}
	manager, _, localFS := nativeManager(t)
	if _, err := manager.hashObject(context.Background(), "missing"); err == nil {
		t.Fatal("missing object hash should fail")
	}
	if err := localFS.WriteFile("obj.txt", []byte("abc"), 0o644); err != nil {
		t.Fatal(err)
	}
	if got, err := manager.hashObject(context.Background(), "obj.txt"); err != nil || got != hashBytes([]byte("abc")) {
		t.Fatalf("hashObject=%q err=%v", got, err)
	}
	cancelled, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := manager.hashObject(cancelled, "obj.txt"); !errors.Is(err, context.Canceled) {
		t.Fatalf("cancelled hashObject error=%v", err)
	}
}

type failingUploadReader struct{}

func (failingUploadReader) Read([]byte) (int, error) { return 0, errors.New("read failed") }

func hashBytes(data []byte) string {
	sum := sha256.Sum256(data)
	return hex.EncodeToString(sum[:])
}
