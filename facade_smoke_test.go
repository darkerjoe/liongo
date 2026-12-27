// +----------------------------------------------------------------------
// | darkerjoe [ TheNightGaveMeBlackEyes,ButIUseThemToSearchForLight ]
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Author: darkerjoe <xujoehall@gmail.com> | <gzxuchao@163.com>
// +----------------------------------------------------------------------
// | Description: Facade forwarding smoke tests for component factories
// +----------------------------------------------------------------------
package liongo

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/darkerjoe/liongo/core"
)

func TestFacadeComponentForwarders(t *testing.T) {
	root := t.TempDir()
	filesystem, err := NewFileSystem("local", map[string]any{"root": root})
	if err != nil {
		t.Fatal(err)
	}
	if filesystem == nil {
		t.Fatal("NewFileSystem returned nil")
	}
	if _, err := NewFileSystem("missing-driver", nil); err == nil {
		t.Fatal("missing filesystem driver should fail")
	}
	cache, err := NewCache("smap", nil)
	if err != nil || cache == nil {
		t.Fatalf("NewCache=%v err=%v", cache, err)
	}
	if _, err := NewCookie("missing-driver", nil); err == nil {
		t.Fatal("missing cookie driver should fail")
	}
	db, err := NewDb("memory", nil)
	if err != nil || db == nil {
		t.Fatalf("NewDb=%v err=%v", db, err)
	}
	_ = db.Close()
	memoryDB, err := NewMemoryDb(nil)
	if err != nil || memoryDB == nil {
		t.Fatalf("NewMemoryDb=%v err=%v", memoryDB, err)
	}
	_ = memoryDB.Close()
	lang, err := NewLang("texter", nil)
	if err != nil || lang == nil {
		t.Fatalf("NewLang=%v err=%v", lang, err)
	}
	if _, err := NewLogger("missing-driver", context.Background(), nil); err == nil {
		t.Fatal("missing logger driver should fail")
	}
	if _, err := NewNotifier("missing-driver", nil); err == nil {
		t.Fatal("missing notifier driver should fail")
	}
	if _, err := NewMysqlWithConf(nil); err == nil {
		t.Fatal("nil mysql options should fail")
	}

	if NewTenantResolver(true) == nil {
		t.Fatal("tenant resolver should not be nil")
	}
	if NewAuthzGuard(AuthzGuardOptions{}) == nil {
		t.Fatal("authz guard should not be nil")
	}
	adminHandler := NewAuthzAdminHandler(nil)
	adminResponse := httptest.NewRecorder()
	adminHandler.ServeHTTP(adminResponse, httptest.NewRequest(http.MethodGet, "/roles", nil))
	if adminResponse.Code != http.StatusServiceUnavailable {
		t.Fatalf("admin handler status=%d", adminResponse.Code)
	}
	if AuthzAdminMiddleware(AuthzAdminGuardOptions{}, http.NotFoundHandler()) == nil {
		t.Fatal("admin middleware should not be nil")
	}
	middleware := AuthzMiddleware(AuthzMiddlewareOptions{}, http.NotFoundHandler())
	middlewareResponse := httptest.NewRecorder()
	middleware.ServeHTTP(middlewareResponse, httptest.NewRequest(http.MethodGet, "/", nil))
	if middlewareResponse.Code != http.StatusServiceUnavailable {
		t.Fatalf("authz middleware status=%d", middlewareResponse.Code)
	}
	if _, err := ScopeFromContext(context.Background()); err == nil {
		t.Fatal("missing scope should fail")
	}
	if _, err := AccessWhere(core.AccessScope{}, nil); err == nil {
		t.Fatal("empty scope should fail")
	}
	if _, err := FieldsFromContext(context.Background()); err == nil {
		t.Fatal("missing fields should fail")
	}
	fields := core.FieldSet{Read: []string{"a"}, Write: []string{"b"}}
	if !FieldReadAllowed(fields, "a") || FieldReadAllowed(fields, "b") || !FieldWriteAllowed(fields, "b") || FieldWriteAllowed(fields, "a") {
		t.Fatal("field allow helpers mismatch")
	}
	filtered := FilterFields(fields, map[string]any{"a": 1, "b": 2})
	if len(filtered) != 1 || filtered["a"] != 1 {
		t.Fatalf("filtered=%v", filtered)
	}
	if err := RequireFieldWrite(fields, []string{"b"}); err != nil {
		t.Fatalf("allowed field write error=%v", err)
	}
	if err := RequireFieldWrite(fields, []string{"a"}); err == nil {
		t.Fatal("disallowed field write should fail")
	}

	if NewFileSystemCollector("local", filesystem) == nil || NewCacheCollector("smap", cache) == nil {
		t.Fatal("collectors should not be nil")
	}
	if HTTPFileSystem(filesystem) == nil || FileHandler(filesystem) == nil || UploadHandler(filesystem, HTTPUploadOptions{}) == nil {
		t.Fatal("filesystem handlers should not be nil")
	}
	if _, err := NewUploadManager(filesystem); err != nil {
		t.Fatalf("NewUploadManager error=%v", err)
	}
	if _, err := ResizeImage(filesystem, "missing.png", "out.png", 1, 1, ImageOptions{}); err == nil {
		t.Fatal("resizing a missing file should fail")
	}
	if _, err := ThumbnailImage(filesystem, "missing.png", "out.png", 1, 1, ImageOptions{}); err == nil {
		t.Fatal("thumbnailing a missing file should fail")
	}
	RegisterImageCodec("noop", ImageCodec{})

	hook := NewAlertHook(nil, AlertOptions{})
	if hook == nil {
		t.Fatal("alert hook should not be nil")
	}
	queue := NewNotifierQueue(nil, QueueOptions{Workers: 1, Buffer: 1})
	if queue == nil {
		t.Fatal("notifier queue should not be nil")
	}
	if err := queue.Close(context.Background()); err != nil {
		t.Fatalf("queue close error=%v", err)
	}

	if NewMetricsRegistry() == nil {
		t.Fatal("metrics registry should not be nil")
	}
	if NewOTelTracer(nil) == nil {
		t.Fatal("otel tracer should not be nil")
	}
	trace := NewTraceContext()
	if trace.TraceID == "" || trace.SpanID == "" {
		t.Fatalf("trace=%+v", trace)
	}
	if _, ok := ParseTraceParent("invalid"); ok {
		t.Fatal("invalid traceparent should be rejected")
	}
	header := http.Header{}
	InjectTraceParent(context.Background(), header)
	ExtractTraceParent(context.Background(), header)

	if NewExpire[int]("id") == nil || NewRange[int]("id") == nil || NewRangeTime("created_at") == nil || NewExpireTime("expired_at") == nil {
		t.Fatal("condition constructors should not be nil")
	}

	if config, err := LoadConfig(t.TempDir()); err != nil || config == nil {
		t.Fatalf("LoadConfig=%v err=%v", config, err)
	}
	entryName := fmt.Sprintf("facade-entry-%d", time.Now().UnixNano())
	RegisterEntry(entryName, func(map[string]any) (core.Entry, error) { return nil, nil })
	if entry, err := NewEntry(entryName, nil); err != nil || entry != nil {
		t.Fatalf("NewEntry=(%v,%v)", entry, err)
	}
	if _, err := NewEntry("facade-missing-entry", nil); err == nil {
		t.Fatal("missing entry should fail")
	}
}
