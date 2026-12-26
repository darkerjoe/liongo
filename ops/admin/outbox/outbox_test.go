// +----------------------------------------------------------------------
// | darkerjoe [ TheNightGaveMeBlackEyes,ButIUseThemToSearchForLight ]
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Author: darkerjoe <xujoehall@gmail.com> | <gzxuchao@163.com>
// +----------------------------------------------------------------------
// | Description: Outbox admin component tests
// +----------------------------------------------------------------------
package outbox

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/darkerjoe/liongo/ops/admin"
)

func TestOutboxReplayDead(t *testing.T) {
	var gotID, gotLimit int64
	component, err := New(Options{
		Replay: func(_ context.Context, id int64, limit int) (int, error) {
			gotID, gotLimit = id, int64(limit)
			return 2, nil
		},
		CountDead: func(context.Context) (int64, error) { return 7, nil },
	})
	if err != nil {
		t.Fatal(err)
	}
	registry := admin.NewRegistry()
	if err := component.Register(registry); err != nil {
		t.Fatal(err)
	}
	handler := registry.Handler(admin.HandlerOptions{})
	request := httptest.NewRequest(http.MethodPost, "/admin/v1/components/outbox/default/actions/replay_dead", strings.NewReader(`{"id":42,"limit":3}`))
	recorder := httptest.NewRecorder()
	handler.ServeHTTP(recorder, request)
	if recorder.Code != http.StatusAccepted {
		t.Fatalf("status=%d body=%s", recorder.Code, recorder.Body.String())
	}
	var operation admin.Operation
	if err := json.Unmarshal(recorder.Body.Bytes(), &operation); err != nil {
		t.Fatal(err)
	}
	deadline := time.Now().Add(time.Second)
	for operation.State != admin.OperationSucceeded {
		if time.Now().After(deadline) {
			t.Fatalf("operation=%+v", operation)
		}
		time.Sleep(5 * time.Millisecond)
		recorder = httptest.NewRecorder()
		handler.ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, "/admin/v1/operations/"+operation.ID, nil))
		if err := json.Unmarshal(recorder.Body.Bytes(), &operation); err != nil {
			t.Fatal(err)
		}
	}
	if gotID != 42 || gotLimit != 3 {
		t.Fatalf("id=%d limit=%d", gotID, gotLimit)
	}
	statusRecorder := httptest.NewRecorder()
	handler.ServeHTTP(statusRecorder, httptest.NewRequest(http.MethodGet, "/admin/v1/status", nil))
	if statusRecorder.Code != http.StatusOK {
		t.Fatalf("status code=%d", statusRecorder.Code)
	}
}
