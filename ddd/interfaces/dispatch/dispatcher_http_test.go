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
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/darkerjoe/liongo/ddd/application/service"
	"github.com/darkerjoe/liongo/ddd/interfaces/dispatch"
	"github.com/darkerjoe/liongo/internal/entry/api"
)

type failingSendResponse struct{ *fakeResponse }

func (r *failingSendResponse) Send() error { return errors.New("send failed") }

type nilParamsRequest struct{ api.Request }

func (nilParamsRequest) LawParams() map[string]any { return nil }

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

func TestDispatchNilRequestNilRegistryAndWriteErrors(t *testing.T) {
	registry := service.NewRegistry()
	registry.MustRegister("task", "create", func() service.Service {
		return serviceFunc(func(context.Context, service.Input) (any, error) {
			return map[string]any{"created": true}, nil
		})
	})
	dispatcher := dispatch.NewDispatcher(registry)

	nilRequest := newFakeResponse()
	dispatcher.Dispatch(nil, nilRequest)
	if nilRequest.code != http.StatusBadRequest {
		t.Fatalf("nil request code=%d", nilRequest.code)
	}
	var nilDispatcher *dispatch.Dispatcher
	nilDispatcherResponse := newFakeResponse()
	nilDispatcher.Dispatch(newAPIRequest(t, "/en/task/create"), nilDispatcherResponse)
	if nilDispatcherResponse.code != http.StatusInternalServerError {
		t.Fatalf("nil dispatcher code=%d", nilDispatcherResponse.code)
	}
	nilRegistryResponse := newFakeResponse()
	dispatch.NewDispatcher(nil).Dispatch(newAPIRequest(t, "/en/task/create"), nilRegistryResponse)
	if nilRegistryResponse.code != http.StatusInternalServerError {
		t.Fatalf("nil registry code=%d", nilRegistryResponse.code)
	}
	sendFailure := &failingSendResponse{fakeResponse: newFakeResponse()}
	dispatcher.Dispatch(newAPIRequest(t, "/en/task/create"), sendFailure)
	if sendFailure.code != http.StatusOK {
		t.Fatalf("send failure code=%d", sendFailure.code)
	}
	noParams := newFakeResponse()
	dispatcher.Dispatch(nilParamsRequest{Request: newAPIRequest(t, "/en/task/create/42")}, noParams)
	if noParams.code != http.StatusOK {
		t.Fatalf("nil params code=%d", noParams.code)
	}
}
