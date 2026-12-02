package ddd_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/darkerjoe/liongo/core"
	"github.com/darkerjoe/liongo/ddd"
	dddresponse "github.com/darkerjoe/liongo/ddd/response"
	_ "github.com/darkerjoe/liongo/internal/request"
)

type fakeResponse struct {
	code    int
	data    any
	page    int
	headers http.Header
	sent    bool
}

func newFakeResponse() *fakeResponse {
	return &fakeResponse{headers: make(http.Header)}
}

func (r *fakeResponse) Header(key string) string { return r.headers.Get(key) }

func (r *fakeResponse) SetHeaders(key, val string) core.Response {
	r.headers.Set(key, val)
	return r
}

func (r *fakeResponse) Data() any { return r.data }

func (r *fakeResponse) SetData(data any) core.Response {
	r.data = data
	return r
}

func (r *fakeResponse) Code() int { return r.code }

func (r *fakeResponse) SetCode(code int) core.Response {
	r.code = code
	return r
}

func (r *fakeResponse) Page() int { return r.page }

func (r *fakeResponse) SetPage(page int) core.Response {
	r.page = page
	return r
}

func (r *fakeResponse) Send() error {
	r.sent = true
	return nil
}

func newAPIRequest(t *testing.T, path string) core.Request {
	t.Helper()
	httpReq := httptest.NewRequest(http.MethodGet, "http://example.com"+path, nil)
	request, err := core.NewRequest("api", httpReq, httptest.NewRecorder())
	if err != nil {
		t.Fatal(err)
	}
	return request
}

func envelopeOf(t *testing.T, response *fakeResponse) dddresponse.Envelope {
	t.Helper()
	env, ok := response.data.(dddresponse.Envelope)
	if !ok {
		t.Fatalf("data 类型 = %T", response.data)
	}
	return env
}

func TestDispatcherSuccess(t *testing.T) {
	registry := ddd.NewRegistry()
	var captured ddd.Input
	registry.MustRegister("task", "create", func() ddd.Service {
		return serviceFunc(func(ctx context.Context, in ddd.Input) (any, error) {
			captured = in
			return map[string]any{"id": "1"}, nil
		})
	})

	request := newAPIRequest(t, "/en/task/create/42")
	request.HR().Header.Set("X-Request-Id", "trace-1")
	response := newFakeResponse()
	ddd.NewDispatcher(registry).Handler()(request, response)

	if !response.sent || response.code != http.StatusOK {
		t.Fatalf("sent=%v code=%d", response.sent, response.code)
	}
	env := envelopeOf(t, response)
	if env.Code != 0 || env.Message != "ok" || env.TraceID != "trace-1" {
		t.Fatalf("envelope = %+v", env)
	}
	if len(captured.Args) != 1 || captured.Args[0] != "42" {
		t.Fatalf("args = %v", captured.Args)
	}
}

func TestDispatcherPageAndError(t *testing.T) {
	registry := ddd.NewRegistry()
	registry.MustRegister("task", "list", func() ddd.Service {
		return serviceFunc(func(context.Context, ddd.Input) (any, error) {
			return ddd.Page{Items: []string{"a", "b"}, Total: 5, Page: 2, Size: 2}, nil
		})
	})
	registry.MustRegister("task", "fail", func() ddd.Service {
		return serviceFunc(func(context.Context, ddd.Input) (any, error) {
			return nil, core.ErrBadRequest("bad input", nil)
		})
	})

	dispatcher := ddd.NewDispatcher(registry)
	response := newFakeResponse()
	dispatcher.Handler()(newAPIRequest(t, "/en/task/list"), response)
	env := envelopeOf(t, response)
	if env.Meta == nil || env.Meta.Total != 5 || env.Meta.Pages != 3 {
		t.Fatalf("meta = %+v", env.Meta)
	}

	response = newFakeResponse()
	dispatcher.Handler()(newAPIRequest(t, "/en/task/fail"), response)
	env = envelopeOf(t, response)
	if response.code != http.StatusBadRequest || env.Code != 40000 || env.Message != "bad input" {
		t.Fatalf("status=%d env=%+v", response.code, env)
	}
}

func TestDispatcherNotFoundAndPanic(t *testing.T) {
	registry := ddd.NewRegistry()
	registry.MustRegister("task", "panic", func() ddd.Service {
		return serviceFunc(func(context.Context, ddd.Input) (any, error) {
			panic("boom")
		})
	})
	dispatcher := ddd.NewDispatcher(registry)

	response := newFakeResponse()
	dispatcher.Handler()(newAPIRequest(t, "/en/task/missing"), response)
	env := envelopeOf(t, response)
	if response.code != http.StatusNotFound || env.Code != 40400 {
		t.Fatalf("status=%d env=%+v", response.code, env)
	}

	response = newFakeResponse()
	dispatcher.Handler()(newAPIRequest(t, "/en/task/panic"), response)
	env = envelopeOf(t, response)
	if response.code != http.StatusInternalServerError || env.Code != 50000 {
		t.Fatalf("status=%d env=%+v", response.code, env)
	}
}

func TestDispatcherSuffixArgs(t *testing.T) {
	registry := ddd.NewRegistry()
	var captured ddd.Input
	registry.MustRegister("task", "create", func() ddd.Service {
		return serviceFunc(func(_ context.Context, in ddd.Input) (any, error) {
			captured = in
			return "ok", nil
		})
	})

	response := newFakeResponse()
	ddd.NewDispatcher(registry).Handler()(newAPIRequest(t, "/en/task/create/42.json"), response)
	if response.code != http.StatusOK {
		t.Fatalf("code = %d, env = %+v", response.code, response.data)
	}
	if len(captured.Args) != 1 || captured.Args[0] != "42" {
		t.Fatalf("args = %v", captured.Args)
	}
}

type serviceFunc func(context.Context, ddd.Input) (any, error)

func (f serviceFunc) Execute(ctx context.Context, in ddd.Input) (any, error) {
	return f(ctx, in)
}
