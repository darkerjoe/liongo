package s3

import (
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"

	"github.com/darkerjoe/liongo/core"
)

type fakeS3 struct {
	mu      sync.Mutex
	objects map[string][]byte
}

func (f *fakeS3) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	f.mu.Lock()
	defer f.mu.Unlock()
	key := strings.TrimPrefix(r.URL.Path, "/bucket/")
	if r.Method == http.MethodGet && r.URL.Query().Get("list-type") == "2" {
		prefix := r.URL.Query().Get("prefix")
		var contents []string
		for name := range f.objects {
			if strings.HasPrefix(name, prefix) {
				contents = append(contents, fmt.Sprintf("<Contents><Key>%s</Key><Size>%d</Size><LastModified>Tue, 07 Dec 2026 00:00:00 GMT</LastModified><ETag>&quot;etag&quot;</ETag></Contents>", name, len(f.objects[name])))
			}
		}
		_, _ = io.WriteString(w, `<ListBucketResult><IsTruncated>false</IsTruncated>`+strings.Join(contents, "")+`</ListBucketResult>`)
		return
	}
	switch r.Method {
	case http.MethodPut:
		if source := r.Header.Get("x-amz-copy-source"); source != "" {
			src := strings.TrimPrefix(source, "/bucket/")
			f.objects[key] = append([]byte(nil), f.objects[src]...)
			w.WriteHeader(http.StatusOK)
			return
		}
		data, _ := io.ReadAll(r.Body)
		f.objects[key] = data
		w.WriteHeader(http.StatusOK)
	case http.MethodGet, http.MethodHead:
		data, ok := f.objects[key]
		if !ok {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Length", fmt.Sprintf("%d", len(data)))
		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		w.Header().Set("ETag", `"etag"`)
		w.Header().Set("Last-Modified", "Tue, 07 Dec 2026 00:00:00 GMT")
		if r.Method == http.MethodGet {
			_, _ = w.Write(data)
		}
	case http.MethodDelete:
		delete(f.objects, key)
		w.WriteHeader(http.StatusNoContent)
	default:
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
	}
}

func newTestS3(t *testing.T) (core.FileSystem, *fakeS3, *httptest.Server) {
	t.Helper()
	fake := &fakeS3{objects: make(map[string][]byte)}
	server := httptest.NewServer(fake)
	fs, err := New(map[string]any{
		"endpoint":         server.URL,
		"region":           "us-east-1",
		"bucket":           "bucket",
		"access_key":       "access",
		"secret_key":       "secret",
		"force_path_style": true,
	})
	if err != nil {
		server.Close()
		t.Fatal(err)
	}
	return fs, fake, server
}

func TestS3CRUDAndURL(t *testing.T) {
	fs, _, server := newTestS3(t)
	defer server.Close()

	if err := fs.WriteFile("a.txt", []byte("hello"), 0o644); err != nil {
		t.Fatal(err)
	}
	data, err := fs.ReadFile("a.txt")
	if err != nil || string(data) != "hello" {
		t.Fatalf("data = %q, err = %v", data, err)
	}
	info, err := fs.Stat("a.txt")
	if err != nil || info.Size != 5 {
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
	if value, err := urlFS.TemporaryURL("a.txt", 60); err != nil || !strings.Contains(value, "X-Amz-Signature=") {
		t.Fatalf("temporary url = %q, err = %v", value, err)
	}
	if err := fs.Remove("a.txt"); err != nil {
		t.Fatal(err)
	}
	if ok, _ := fs.Exists("a.txt"); ok {
		t.Fatal("removed file still exists")
	}
}

func TestS3CreateAndReadDir(t *testing.T) {
	fs, _, server := newTestS3(t)
	defer server.Close()

	file, err := fs.Create("dir/file.txt")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := file.Write([]byte("created")); err != nil {
		t.Fatal(err)
	}
	if err := file.Close(); err != nil {
		t.Fatal(err)
	}
	entries, err := fs.ReadDir("dir")
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 1 || entries[0].Name() != "file.txt" {
		t.Fatalf("entries = %v", entries)
	}
	file, err = fs.Open("dir/file.txt")
	if err != nil {
		t.Fatal(err)
	}
	data, _ := io.ReadAll(file)
	_ = file.Close()
	if string(data) != "created" {
		t.Fatalf("data = %q", data)
	}
	if err := fs.RemoveAll("dir"); err != nil {
		t.Fatal(err)
	}
	if ok, _ := fs.Exists("dir/file.txt"); ok {
		t.Fatal("RemoveAll did not remove")
	}
}
