// +----------------------------------------------------------------------
// | darkerjoe [ TheNightGaveMeBlackEyes,ButIUseThemToSearchForLight ]
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Author: darkerjoe <xujoehall@gmail.com> | <gzxuchao@163.com>
// +----------------------------------------------------------------------
// | Description: API entry registry, error mapping and route pipeline tests
// +----------------------------------------------------------------------
package api

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/darkerjoe/liongo/core"
)

type traceRequest struct {
	Request
	header map[string][]string
}

func (r traceRequest) Header() map[string][]string { return r.header }

type stubRouteDispatcher struct {
	reply core.Reply
	err   error
	calls int
	last  core.RouteRequest
}

func (s *stubRouteDispatcher) DispatchRoute(_ context.Context, request core.RouteRequest) (core.Reply, error) {
	s.calls++
	s.last = request
	return s.reply, s.err
}

type stubDispatcher struct{ err error }

func (s stubDispatcher) Dispatch(context.Context, core.Invocation) (core.Reply, error) {
	return core.Reply{}, s.err
}

func TestEntryNameAndConfigEdges(t *testing.T) {
	entry, err := New(map[string]any{"addr": "127.0.0.1:0"})
	if err != nil {
		t.Fatal(err)
	}
	if entry.Name() != "api" {
		t.Fatalf("name=%q", entry.Name())
	}
	if _, err := New(map[string]any{"addr": "127.0.0.1:0", "oauth": map[string]any{"driver": "missing-driver"}}); err == nil || !strings.Contains(err.Error(), "create oauth driver") {
		t.Fatalf("invalid oauth driver error=%v", err)
	}

	cases := []struct {
		name string
		in   any
		want []string
	}{
		{name: "string slice", in: []string{"a", "b"}, want: []string{"a", "b"}},
		{name: "any slice", in: []any{"a", 1, "b"}, want: []string{"a", "b"}},
		{name: "fields", in: "a b", want: []string{"a", "b"}},
		{name: "unsupported", in: 42, want: nil},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := stringsFrom(tc.in)
			if len(got) != len(tc.want) {
				t.Fatalf("stringsFrom=%v, want %v", got, tc.want)
			}
			for i := range got {
				if got[i] != tc.want[i] {
					t.Fatalf("stringsFrom=%v, want %v", got, tc.want)
				}
			}
		})
	}
}

func TestComponentRegistryFactories(t *testing.T) {
	suffix := fmt.Sprintf("%d", time.Now().UnixNano())
	requestName := "e06-request-" + suffix
	responseName := "e06-response-" + suffix
	sessionName := "e06-session-" + suffix
	RegisterRequest(requestName, func(*http.Request, http.ResponseWriter) (Request, error) {
		return nil, nil
	})
	if request, err := NewRequest(requestName, nil, nil); err != nil || request != nil {
		t.Fatalf("NewRequest=(%v,%v)", request, err)
	}
	if _, err := NewRequest("e06-missing-request", nil, nil); err == nil {
		t.Fatal("missing request should fail")
	}
	RegisterResponse(responseName, func(Request, map[string]any) (Response, error) {
		return nil, nil
	})
	if response, err := NewResponse(responseName, nil, nil); err != nil || response != nil {
		t.Fatalf("NewResponse=(%v,%v)", response, err)
	}
	if _, err := NewResponse("e06-missing-response", nil, nil); err == nil {
		t.Fatal("missing response should fail")
	}
	RegisterSession(sessionName, func(Request, map[string]any) (core.Session, error) {
		return nil, nil
	})
	if session, err := NewSession(sessionName, nil, nil); err != nil || session != nil {
		t.Fatalf("NewSession=(%v,%v)", session, err)
	}
	if _, err := NewSession("e06-missing-session", nil, nil); err == nil {
		t.Fatal("missing session should fail")
	}

	assertPanics(t, func() {
		RegisterRequest(requestName, func(*http.Request, http.ResponseWriter) (Request, error) { return nil, nil })
	})
	assertPanics(t, func() {
		RegisterResponse(responseName, func(Request, map[string]any) (Response, error) { return nil, nil })
	})
	assertPanics(t, func() {
		RegisterSession(sessionName, func(Request, map[string]any) (core.Session, error) { return nil, nil })
	})

	if got := TraceID(nil); got != "" {
		t.Fatalf("nil trace=%q", got)
	}
	if got := TraceID(traceRequest{header: map[string][]string{"X-Request-Id": {"trace-1"}}}); got != "trace-1" {
		t.Fatalf("trace=%q", got)
	}
	if got := TraceID(traceRequest{header: map[string][]string{"Other": {"x"}}}); got != "" {
		t.Fatalf("missing trace=%q", got)
	}
}

func assertPanics(t *testing.T, fn func()) {
	t.Helper()
	defer func() {
		if recover() == nil {
			t.Fatal("expected panic")
		}
	}()
	fn()
}

func TestWriteErrorMapping(t *testing.T) {
	cases := []struct {
		name   string
		err    error
		status int
		body   string
		allow  string
	}{
		{name: "route not found", err: core.ErrRouteNotFound, status: http.StatusNotFound, body: "not found"},
		{name: "method not allowed", err: &core.MethodNotAllowedError{Allowed: []string{"GET", "POST"}}, status: http.StatusMethodNotAllowed, body: "method not allowed", allow: "GET, POST"},
		{name: "method without allowed", err: core.ErrMethodNotAllowed, status: http.StatusMethodNotAllowed, body: "method not allowed"},
		{name: "app error", err: &core.AppError{HTTPStatus: http.StatusTeapot, Message: "teapot"}, status: http.StatusTeapot, body: "teapot"},
		{name: "unknown", err: errors.New("boom"), status: http.StatusInternalServerError, body: "internal server error"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			recorder := httptest.NewRecorder()
			WriteError(recorder, tc.err)
			if recorder.Code != tc.status {
				t.Fatalf("code=%d, want %d", recorder.Code, tc.status)
			}
			if !strings.Contains(recorder.Body.String(), tc.body) {
				t.Fatalf("body=%q, want %q", recorder.Body.String(), tc.body)
			}
			if tc.allow != "" && recorder.Header().Get("Allow") != tc.allow {
				t.Fatalf("Allow=%q, want %q", recorder.Header().Get("Allow"), tc.allow)
			}
		})
	}
}

func TestEntryHandlerAndRoutePipeline(t *testing.T) {
	entryIface, err := New(map[string]any{"addr": "127.0.0.1:0"})
	if err != nil {
		t.Fatal(err)
	}
	entry := entryIface.(*Entry)
	nilDispatcher := httptest.NewRecorder()
	entry.handler(nil).ServeHTTP(nilDispatcher, httptest.NewRequest(http.MethodGet, "/", nil))
	if nilDispatcher.Code != http.StatusInternalServerError || !strings.Contains(nilDispatcher.Body.String(), "dispatcher is nil") {
		t.Fatalf("nil dispatcher code=%d body=%s", nilDispatcher.Code, nilDispatcher.Body.String())
	}
	dispatch := httptest.NewRecorder()
	entry.handler(stubDispatcher{err: errors.New("dispatch failed")}).ServeHTTP(dispatch, httptest.NewRequest(http.MethodGet, "/", nil))
	if dispatch.Code != http.StatusInternalServerError || !strings.Contains(dispatch.Body.String(), "dispatch failed") {
		t.Fatalf("dispatch error code=%d body=%s", dispatch.Code, dispatch.Body.String())
	}

	routeEntryIface, err := New(map[string]any{"addr": "127.0.0.1:0", "use_route": true})
	if err != nil {
		t.Fatal(err)
	}
	routeEntry := routeEntryIface.(*Entry)
	notRoute := httptest.NewRecorder()
	routeEntry.handler(stubDispatcher{}).ServeHTTP(notRoute, httptest.NewRequest(http.MethodGet, "/", nil))
	if notRoute.Code != http.StatusInternalServerError || !strings.Contains(notRoute.Body.String(), "route dispatcher is not available") {
		t.Fatalf("non route dispatcher code=%d body=%s", notRoute.Code, notRoute.Body.String())
	}

	ctx := context.Background()
	okDispatcher := &stubRouteDispatcher{reply: core.Reply{Data: map[string]bool{"ok": true}}}
	recorder := httptest.NewRecorder()
	ServeRoute(ctx, okDispatcher, recorder, httptest.NewRequest(http.MethodGet, "/api/items?x=1", nil), 0, "api", nil)
	if recorder.Code != http.StatusOK || !strings.Contains(recorder.Body.String(), `"ok":true`) {
		t.Fatalf("serve route code=%d body=%s", recorder.Code, recorder.Body.String())
	}
	if okDispatcher.calls != 1 || okDispatcher.last.Target != "/api/items" {
		t.Fatalf("dispatcher calls=%d target=%q", okDispatcher.calls, okDispatcher.last.Target)
	}

	fallbackCalled := false
	fallback := http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		fallbackCalled = true
		w.Header().Set("X-Fallback", "yes")
		_, _ = w.Write([]byte("fallback"))
	})
	notFound := &stubRouteDispatcher{err: core.ErrRouteNotFound}
	fallbackRecorder := httptest.NewRecorder()
	ServeRouteWithFallback(ctx, notFound, fallbackRecorder, httptest.NewRequest(http.MethodGet, "/missing", nil), 0, "api", nil, fallback)
	if !fallbackCalled || fallbackRecorder.Header().Get("X-Fallback") != "yes" {
		t.Fatalf("fallback called=%v headers=%v", fallbackCalled, fallbackRecorder.Header())
	}

	methodRecorder := httptest.NewRecorder()
	ServeRoute(ctx, &stubRouteDispatcher{err: &core.MethodNotAllowedError{Allowed: []string{"GET"}}}, methodRecorder, httptest.NewRequest(http.MethodPost, "/items", nil), 0, "api", nil)
	if methodRecorder.Code != http.StatusMethodNotAllowed || methodRecorder.Header().Get("Allow") != "GET" {
		t.Fatalf("method code=%d allow=%q", methodRecorder.Code, methodRecorder.Header().Get("Allow"))
	}

	appErrorRecorder := httptest.NewRecorder()
	ServeRoute(ctx, &stubRouteDispatcher{err: core.ErrBadRequest("bad input", nil)}, appErrorRecorder, httptest.NewRequest(http.MethodGet, "/items", nil), 0, "api", nil)
	if appErrorRecorder.Code != http.StatusBadRequest || !strings.Contains(appErrorRecorder.Body.String(), "bad input") {
		t.Fatalf("app error code=%d body=%s", appErrorRecorder.Code, appErrorRecorder.Body.String())
	}

	handled := httptest.NewRecorder()
	ServeRoute(ctx, &stubRouteDispatcher{reply: core.Reply{Attributes: map[string]any{"api.handled": true}}}, handled, httptest.NewRequest(http.MethodGet, "/handled", nil), 0, "api", nil)
	if handled.Body.Len() != 0 {
		t.Fatalf("handled body=%q", handled.Body.String())
	}

	tooLargeRequest := httptest.NewRequest(http.MethodPost, "/items", strings.NewReader("0123456789"))
	tooLargeRequest.ContentLength = 10
	tooLarge := httptest.NewRecorder()
	ServeRoute(ctx, &stubRouteDispatcher{reply: core.Reply{Data: "ok"}}, tooLarge, tooLargeRequest, 5, "api", nil)
	if tooLarge.Code != http.StatusRequestEntityTooLarge {
		t.Fatalf("too large code=%d body=%s", tooLarge.Code, tooLarge.Body.String())
	}
}
