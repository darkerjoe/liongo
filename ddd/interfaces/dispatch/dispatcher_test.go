// +----------------------------------------------------------------------
// | darkerjoe [ TheNightGaveMeBlackEyes,ButIUseThemToSearchForLight ]
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Author: darkerjoe <xujoehall@gmail.com> | <gzxuchao@163.com>
// +----------------------------------------------------------------------
// | Description: 单元测试：dispatcher_test.go
// +----------------------------------------------------------------------

package dispatch_test

import (
	"context"
	"errors"
	"github.com/darkerjoe/liongo/internal/entry/api"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/darkerjoe/liongo/core"
	"github.com/darkerjoe/liongo/ddd/application/service"
	"github.com/darkerjoe/liongo/ddd/interfaces/dispatch"
	ilang "github.com/darkerjoe/liongo/internal/lang"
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

func (r *fakeResponse) SetHeaders(key, val string) api.Response {
	r.headers.Set(key, val)
	return r
}

func (r *fakeResponse) Data() any { return r.data }

func (r *fakeResponse) SetData(data any) api.Response {
	r.data = data
	return r
}

func (r *fakeResponse) Code() int { return r.code }

func (r *fakeResponse) SetCode(code int) api.Response {
	r.code = code
	return r
}

func (r *fakeResponse) Page() int { return r.page }

func (r *fakeResponse) SetPage(page int) api.Response {
	r.page = page
	return r
}

func (r *fakeResponse) Send() error {
	r.sent = true
	return nil
}

func newAPIRequest(t *testing.T, path string) api.Request {
	t.Helper()
	httpReq := httptest.NewRequest(http.MethodGet, "http://example.com"+path, nil)
	request, err := api.NewRequest("api", httpReq, httptest.NewRecorder())
	if err != nil {
		t.Fatal(err)
	}
	return request
}

func envelopeOf(t *testing.T, response *fakeResponse) core.Envelope {
	t.Helper()
	env, ok := response.data.(core.Envelope)
	if !ok {
		t.Fatalf("data 类型 = %T", response.data)
	}
	return env
}

func TestDispatcherSuccess(t *testing.T) {
	registry := service.NewRegistry()
	var captured service.Input
	registry.MustRegister("task", "create", func() service.Service {
		return serviceFunc(func(ctx context.Context, in service.Input) (any, error) {
			captured = in
			return map[string]any{"id": "1"}, nil
		})
	})

	request := newAPIRequest(t, "/en/task/create/42")
	request.HR().Header.Set("X-Request-Id", "trace-1")
	response := newFakeResponse()
	dispatch.NewDispatcher(registry).Dispatch(request, response)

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

func TestDispatcherDispatchFor(t *testing.T) {
	registry := service.NewRegistry()
	registry.MustRegister("task", "create", func() service.Service {
		return serviceFunc(func(context.Context, service.Input) (any, error) {
			return map[string]any{"id": "1"}, nil
		})
	})
	response := newFakeResponse()
	dispatch.NewDispatcher(registry).DispatchFor("task", "create",
		newAPIRequest(t, "/en/app/demo/ignored"), response,
	)
	env := envelopeOf(t, response)
	if response.code != http.StatusOK || env.Code != 0 {
		t.Fatalf("status=%d env=%+v", response.code, env)
	}
}

func TestDispatcherPageAndError(t *testing.T) {
	registry := service.NewRegistry()
	registry.MustRegister("task", "list", func() service.Service {
		return serviceFunc(func(context.Context, service.Input) (any, error) {
			return service.Page{Items: []string{"a", "b"}, Total: 5, Page: 2, Size: 2}, nil
		})
	})
	registry.MustRegister("task", "fail", func() service.Service {
		return serviceFunc(func(context.Context, service.Input) (any, error) {
			return nil, core.ErrBadRequest("bad input", nil)
		})
	})

	dispatcher := dispatch.NewDispatcher(registry)
	response := newFakeResponse()
	dispatcher.Dispatch(newAPIRequest(t, "/en/task/list"), response)
	env := envelopeOf(t, response)
	if env.Meta == nil || env.Meta.Total != 5 || env.Meta.Pages != 3 {
		t.Fatalf("meta = %+v", env.Meta)
	}

	response = newFakeResponse()
	dispatcher.Dispatch(newAPIRequest(t, "/en/task/fail"), response)
	env = envelopeOf(t, response)
	if response.code != http.StatusBadRequest || env.Code != 40000 || env.Message != "bad input" {
		t.Fatalf("status=%d env=%+v", response.code, env)
	}
}

func TestDispatcherLocalizedNotFound(t *testing.T) {
	texter, err := ilang.NewTexter(nil)
	if err != nil {
		t.Fatal(err)
	}
	dispatcher := dispatch.NewDispatcher(service.NewRegistry(), dispatch.WithLang(texter))

	response := newFakeResponse()
	dispatcher.Dispatch(newAPIRequest(t, "/en/task/missing?ml=zh-CN"), response)
	env := envelopeOf(t, response)
	if response.code != http.StatusNotFound || env.Code != 40400 || env.Message != "服务不存在" {
		t.Fatalf("status=%d env=%+v", response.code, env)
	}
}

func TestDispatcherLocalizedInternal(t *testing.T) {
	texter, err := ilang.NewTexter(nil)
	if err != nil {
		t.Fatal(err)
	}
	registry := service.NewRegistry()
	registry.MustRegister("task", "fail500", func() service.Service {
		return serviceFunc(func(context.Context, service.Input) (any, error) {
			return nil, errors.New("db down")
		})
	})
	dispatcher := dispatch.NewDispatcher(registry, dispatch.WithLang(texter))

	response := newFakeResponse()
	dispatcher.Dispatch(newAPIRequest(t, "/en/task/fail500?ml=zh-CN"), response)
	env := envelopeOf(t, response)
	if response.code != http.StatusInternalServerError || env.Code != 50000 || env.Message != "服务器内部错误" {
		t.Fatalf("status=%d env=%+v", response.code, env)
	}
	if strings.Contains(env.Message, "db down") {
		t.Fatalf("internal detail leaked: %+v", env)
	}
}

func TestDispatcherNotFoundAndPanic(t *testing.T) {
	registry := service.NewRegistry()
	registry.MustRegister("task", "panic", func() service.Service {
		return serviceFunc(func(context.Context, service.Input) (any, error) {
			panic("boom")
		})
	})
	dispatcher := dispatch.NewDispatcher(registry)

	response := newFakeResponse()
	dispatcher.Dispatch(newAPIRequest(t, "/en/task/missing"), response)
	env := envelopeOf(t, response)
	if response.code != http.StatusNotFound || env.Code != 40400 {
		t.Fatalf("status=%d env=%+v", response.code, env)
	}

	response = newFakeResponse()
	dispatcher.Dispatch(newAPIRequest(t, "/en/task/panic"), response)
	env = envelopeOf(t, response)
	if response.code != http.StatusInternalServerError || env.Code != 50000 {
		t.Fatalf("status=%d env=%+v", response.code, env)
	}
}

func TestDispatcherSuffixArgs(t *testing.T) {
	registry := service.NewRegistry()
	var captured service.Input
	registry.MustRegister("task", "create", func() service.Service {
		return serviceFunc(func(_ context.Context, in service.Input) (any, error) {
			captured = in
			return "ok", nil
		})
	})

	response := newFakeResponse()
	dispatch.NewDispatcher(registry).Dispatch(newAPIRequest(t, "/en/task/create/42.json"), response)
	if response.code != http.StatusOK {
		t.Fatalf("code = %d, env = %+v", response.code, response.data)
	}
	if len(captured.Args) != 1 || captured.Args[0] != "42" {
		t.Fatalf("args = %v", captured.Args)
	}
}

type serviceFunc func(context.Context, service.Input) (any, error)

func (f serviceFunc) Execute(ctx context.Context, in service.Input) (any, error) {
	return f(ctx, in)
}
