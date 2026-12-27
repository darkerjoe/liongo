// +----------------------------------------------------------------------
// | darkerjoe [ TheNightGaveMeBlackEyes,ButIUseThemToSearchForLight ]
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Author: darkerjoe <xujoehall@gmail.com> | <gzxuchao@163.com>
// +----------------------------------------------------------------------
// | Description: Dispatch HTTP handler and URL fallback tests
// +----------------------------------------------------------------------
package dispatch_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/darkerjoe/liongo/ddd/application/service"
	"github.com/darkerjoe/liongo/ddd/interfaces/dispatch"
)

func TestDispatcherServeHTTPAndFallbackRoutes(t *testing.T) {
	registry := service.NewRegistry()
	registry.MustRegister("task", "create", func() service.Service {
		return serviceFunc(func(context.Context, service.Input) (any, error) {
			return map[string]any{"created": true}, nil
		})
	})
	dispatcher := dispatch.NewDispatcher(registry)

	recorder := httptest.NewRecorder()
	dispatcher.ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, "/en/task/create/42", nil))
	if recorder.Code != http.StatusOK || !strings.Contains(recorder.Body.String(), "created") {
		t.Fatalf("three-part route code=%d body=%s", recorder.Code, recorder.Body.String())
	}

	fallback := httptest.NewRecorder()
	dispatcher.ServeHTTP(fallback, httptest.NewRequest(http.MethodGet, "/task/create", nil))
	if fallback.Code != http.StatusOK || !strings.Contains(fallback.Body.String(), "created") {
		t.Fatalf("two-segment fallback code=%d body=%s", fallback.Code, fallback.Body.String())
	}

	missing := httptest.NewRecorder()
	dispatcher.ServeHTTP(missing, httptest.NewRequest(http.MethodGet, "/single", nil))
	if missing.Code != http.StatusNotFound {
		t.Fatalf("single-segment route code=%d body=%s", missing.Code, missing.Body.String())
	}
}
