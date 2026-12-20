// +----------------------------------------------------------------------
// | darkerjoe [ TheNightGaveMeBlackEyes,ButIUseThemToSearchForLight ]
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Author: darkerjoe <xujoehall@gmail.com> | <gzxuchao@163.com>
// +----------------------------------------------------------------------
// | Description: 单元测试：oss_test.go
// +----------------------------------------------------------------------

package oss

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"sync"
	"testing"

	"github.com/darkerjoe/liongo/v8/core"
	"github.com/darkerjoe/liongo/v8/internal/filesystem/upload"
)

type fakeOSS struct {
	mu       sync.Mutex
	objects  map[string][]byte
	uploads  map[string]map[int][]byte
	failGETs int
}

func (f *fakeOSS) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	f.mu.Lock()
	defer f.mu.Unlock()
	key := strings.TrimPrefix(r.URL.Path, "/bucket/")
	if r.Method == http.MethodGet && f.failGETs > 0 {
		f.failGETs--
		http.Error(w, "temporary", http.StatusInternalServerError)
		return
	}
	query := r.URL.Query()
	if _, ok := query["uploads"]; ok && r.Method == http.MethodPost {
		id := "upload-1"
		f.uploads[id] = make(map[int][]byte)
		_, _ = io.WriteString(w, `<InitiateMultipartUploadResult><UploadId>`+id+`</UploadId></InitiateMultipartUploadResult>`)
		return
	}
	if uploadID := query.Get("uploadId"); uploadID != "" {
		switch r.Method {
		case http.MethodPut:
			index, _ := strconv.Atoi(query.Get("partNumber"))
			data, _ := io.ReadAll(r.Body)
			f.uploads[uploadID][index-1] = data
			w.Header().Set("ETag", fmt.Sprintf(`"etag-%d"`, index))
			w.WriteHeader(http.StatusOK)
			return
		case http.MethodGet:
			var parts []string
			for index, data := range f.uploads[uploadID] {
				parts = append(parts, fmt.Sprintf(`<Part><PartNumber>%d</PartNumber><ETag>"etag-%d"</ETag><Size>%d</Size></Part>`, index+1, index+1, len(data)))
			}
			_, _ = io.WriteString(w, `<ListPartsResult>`+strings.Join(parts, "")+`</ListPartsResult>`)
			return
		case http.MethodPost:
			var data []byte
			for index := 0; ; index++ {
				part, ok := f.uploads[uploadID][index]
				if !ok {
					break
				}
				data = append(data, part...)
			}
			f.objects[key] = data
			delete(f.uploads, uploadID)
			_, _ = io.WriteString(w, `<CompleteMultipartUploadResult/>`)
			return
		case http.MethodDelete:
			delete(f.uploads, uploadID)
			w.WriteHeader(http.StatusNoContent)
			return
		}
	}
	if r.Method == http.MethodGet && (key == "" || query.Has("prefix")) {
		prefix := query.Get("prefix")
		var contents []string
		for name := range f.objects {
			if strings.HasPrefix(name, prefix) {
				contents = append(contents, fmt.Sprintf(`<Contents><Key>%s</Key><Size>%d</Size><LastModified>Tue, 07 Dec 2026 00:00:00 GMT</LastModified><ETag>&quot;etag&quot;</ETag></Contents>`, name, len(f.objects[name])))
			}
		}
		_, _ = io.WriteString(w, `<ListBucketResult><IsTruncated>false</IsTruncated>`+strings.Join(contents, "")+`</ListBucketResult>`)
		return
	}
	switch r.Method {
	case http.MethodPut:
		if source := r.Header.Get("x-oss-copy-source"); source != "" {
			src := strings.TrimPrefix(source, "/bucket/")
			f.objects[key] = append([]byte(nil), f.objects[src]...)
			w.WriteHeader(http.StatusOK)
			return
		}
		data, _ := io.ReadAll(r.Body)
		f.objects[key] = data
		w.WriteHeader(http.StatusOK)
	case http.MethodHead:
		data, ok := f.objects[key]
		if !ok {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Length", fmt.Sprintf("%d", len(data)))
		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		w.Header().Set("ETag", `"etag"`)
		w.Header().Set("Last-Modified", "Tue, 07 Dec 2026 00:00:00 GMT")
	case http.MethodGet:
		data, ok := f.objects[key]
		if !ok {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Length", fmt.Sprintf("%d", len(data)))
		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		w.Header().Set("ETag", `"etag"`)
		_, _ = w.Write(data)
	case http.MethodDelete:
		delete(f.objects, key)
		w.WriteHeader(http.StatusNoContent)
	default:
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
	}
}

func newTestOSS(t *testing.T) (core.FileSystem, *fakeOSS, *httptest.Server) {
	t.Helper()
	fake := &fakeOSS{objects: make(map[string][]byte), uploads: make(map[string]map[int][]byte)}
	server := httptest.NewServer(fake)
	fs, err := New(map[string]any{
		"endpoint":          server.URL,
		"bucket":            "bucket",
		"access_key_id":     "access",
		"access_key_secret": "secret",
		"force_path_style":  true,
	})
	if err != nil {
		server.Close()
		t.Fatal(err)
	}
	return fs, fake, server
}

func TestOSSCRUDAndURL(t *testing.T) {
	fs, _, server := newTestOSS(t)
	defer server.Close()
	if err := fs.WriteFile("a.txt", []byte("hello"), 0o644); err != nil {
		t.Fatal(err)
	}
	data, err := fs.ReadFile("a.txt")
	if err != nil || string(data) != "hello" {
		t.Fatalf("data = %q, err = %v", data, err)
	}
	if info, err := fs.Stat("a.txt"); err != nil || info.Size != 5 {
		t.Fatalf("info = %+v, err = %v", info, err)
	}
	if err := fs.Copy("a.txt", "b.txt"); err != nil {
		t.Fatal(err)
	}
	if err := fs.Rename("b.txt", "c.txt"); err != nil {
		t.Fatal(err)
	}
	if ok, _ := fs.Exists("c.txt"); !ok {
		t.Fatal("renamed file missing")
	}
	urlFS := fs.(core.URLFileSystem)
	if value, err := urlFS.URL("a.txt"); err != nil || !strings.Contains(value, "a.txt") {
		t.Fatalf("url = %q, err = %v", value, err)
	}
	if value, err := urlFS.TemporaryURL("a.txt", 60); err != nil || !strings.Contains(value, "Signature=") {
		t.Fatalf("temporary url = %q, err = %v", value, err)
	}
}

func TestOSSConcurrentReads(t *testing.T) {
	fs, _, server := newTestOSS(t)
	defer server.Close()
	if err := fs.WriteFile("concurrent.txt", []byte("concurrent"), 0o644); err != nil {
		t.Fatal(err)
	}
	var wg sync.WaitGroup
	errs := make(chan error, 16)
	for i := 0; i < 16; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			data, err := fs.ReadFile("concurrent.txt")
			if err != nil {
				errs <- err
				return
			}
			if string(data) != "concurrent" {
				errs <- fmt.Errorf("unexpected data %q", data)
			}
		}()
	}
	wg.Wait()
	close(errs)
	for err := range errs {
		t.Fatal(err)
	}
}

func TestOSSRetryExhausted(t *testing.T) {
	fs, fake, server := newTestOSS(t)
	defer server.Close()
	if err := fs.WriteFile("retry-fail.txt", []byte("data"), 0o644); err != nil {
		t.Fatal(err)
	}
	fake.failGETs = 10
	if _, err := fs.ReadFile("retry-fail.txt"); err == nil {
		t.Fatal("expected retry exhaustion error")
	}
}

func TestOSSFileSystemStats(t *testing.T) {
	fs, _, server := newTestOSS(t)
	defer server.Close()
	if err := fs.WriteFile("stats.txt", []byte("stats"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := fs.ReadFile("stats.txt"); err != nil {
		t.Fatal(err)
	}
	stats := fs.(*OSS).FileSystemStats()
	if stats.Writes == 0 || stats.Reads == 0 || stats.BytesWritten < 5 || stats.BytesRead < 5 {
		t.Fatalf("stats = %+v", stats)
	}
}

func TestOSSPutMemoryLimit(t *testing.T) {
	fs, _, server := newTestOSS(t)
	defer server.Close()
	fs.(*OSS).maxBufferedPut = 4
	if _, err := fs.Put("large.txt", strings.NewReader("hello")); !errors.Is(err, core.ErrTooLarge) {
		t.Fatalf("put err = %v", err)
	}
	file, err := fs.Create("large2.txt")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := file.Write([]byte("hello")); !errors.Is(err, core.ErrTooLarge) {
		t.Fatalf("create write err = %v", err)
	}
}

func TestOSSMultipartAndManager(t *testing.T) {
	fs, _, server := newTestOSS(t)
	defer server.Close()
	native := fs.(core.MultipartFileSystem)
	id, err := native.InitMultipart(context.Background(), "large.bin")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := native.PutPart(context.Background(), id, "large.bin", 0, strings.NewReader("hello "), 6); err != nil {
		t.Fatal(err)
	}
	if _, err := native.PutPart(context.Background(), id, "large.bin", 1, strings.NewReader("world"), 5); err != nil {
		t.Fatal(err)
	}
	parts, err := native.ListParts(context.Background(), id, "large.bin")
	if err != nil || len(parts) != 2 {
		t.Fatalf("parts = %v, err = %v", parts, err)
	}
	if _, err := native.CompleteMultipart(context.Background(), id, "large.bin", parts); err != nil {
		t.Fatal(err)
	}
	data, err := fs.ReadFile("large.bin")
	if err != nil || string(data) != "hello world" {
		t.Fatalf("data = %q, err = %v", data, err)
	}

	manager, err := upload.NewManager(fs)
	if err != nil {
		t.Fatal(err)
	}
	session, err := manager.Init(context.Background(), core.InitUpload{
		Dir: "media", Filename: "m.txt", Naming: "{uuid}{ext}", TotalSize: 8, ChunkSize: 4,
	})
	if err != nil {
		t.Fatal(err)
	}
	for index := 0; index < 2; index++ {
		if err := manager.PutChunk(context.Background(), session.ID, index, strings.NewReader("abcd"), 4, ""); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := manager.Complete(context.Background(), session.ID); err != nil {
		t.Fatal(err)
	}
	entries, err := fs.ReadDir("media")
	if err != nil || len(entries) != 1 {
		t.Fatalf("entries = %v, err = %v", entries, err)
	}
}
