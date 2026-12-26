// +----------------------------------------------------------------------
// | darkerjoe [ TheNightGaveMeBlackEyes,ButIUseThemToSearchForLight ]
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Author: darkerjoe <xujoehall@gmail.com> | <gzxuchao@163.com>
// +----------------------------------------------------------------------
// | Description: Mountable projection status handler tests
// +----------------------------------------------------------------------
package projection

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/darkerjoe/liongo/ddd/infrastructure/eventstore"
)

func TestStatusHandler(t *testing.T) {
	store := eventstore.NewMemory()
	projector, err := NewProjector(Options{
		Store: store, Projection: newTestProjection(), Checkpoints: NewMemoryCheckpoints(),
		BatchSize: 10, MaxAttempts: 1, Backoff: time.Millisecond,
	})
	if err != nil {
		t.Fatal(err)
	}
	runner, err := NewRunner(projector)
	if err != nil {
		t.Fatal(err)
	}
	metrics := http.HandlerFunc(func(rw http.ResponseWriter, _ *http.Request) {
		_, _ = rw.Write([]byte("# metrics\n"))
	})
	handler := NewStatusHandler(runner, metrics)
	for _, path := range []string{"/status", "/healthz", "/metrics"} {
		recorder := httptest.NewRecorder()
		handler.ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, path, nil))
		if recorder.Code != http.StatusOK {
			t.Fatalf("path=%s code=%d", path, recorder.Code)
		}
	}
}
