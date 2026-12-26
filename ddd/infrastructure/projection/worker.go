// +----------------------------------------------------------------------
// | darkerjoe [ TheNightGaveMeBlackEyes,ButIUseThemToSearchForLight ]
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Author: darkerjoe <xujoehall@gmail.com> | <gzxuchao@163.com>
// +----------------------------------------------------------------------
// | Description: Standalone projection worker with HTTP status/health
// +----------------------------------------------------------------------
package projection

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"time"
)

// Worker runs a projector group in a dedicated process and exposes /healthz
// and /status for operational checks. Applications build their own worker main
// with their concrete projections.
type Worker struct {
	runner *Runner
	addr   string
	mux    *http.ServeMux
}

// NewWorker creates a standalone worker. The address defaults to ":9090".
func NewWorker(projectors []*Projector, addr string) (*Worker, error) {
	runner, err := NewRunner(projectors...)
	if err != nil {
		return nil, err
	}
	if addr == "" {
		addr = ":9090"
	}
	worker := &Worker{runner: runner, addr: addr, mux: http.NewServeMux()}
	worker.mux.HandleFunc("/healthz", worker.health)
	worker.mux.HandleFunc("/status", worker.status)
	return worker, nil
}

// Handler exposes the worker HTTP routes for embedding or tests.
func (w *Worker) Handler() http.Handler {
	if w == nil {
		return nil
	}
	return w.mux
}

func (w *Worker) status(rw http.ResponseWriter, r *http.Request) {
	statuses, err := w.runner.Status(r.Context())
	if err != nil {
		http.Error(rw, err.Error(), http.StatusInternalServerError)
		return
	}
	rw.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(rw).Encode(statuses)
}

func (w *Worker) health(rw http.ResponseWriter, r *http.Request) {
	statuses, err := w.runner.Status(r.Context())
	if err != nil {
		http.Error(rw, err.Error(), http.StatusInternalServerError)
		return
	}
	healthy := true
	for _, status := range statuses {
		if status.LastError != "" || status.Failures > 0 {
			healthy = false
			break
		}
	}
	code := http.StatusOK
	state := "ok"
	if !healthy {
		code = http.StatusServiceUnavailable
		state = "degraded"
	}
	rw.Header().Set("Content-Type", "application/json")
	rw.WriteHeader(code)
	_ = json.NewEncoder(rw).Encode(map[string]any{"status": state, "projectors": statuses})
}

// Run starts the HTTP status server and the projector runner. Either side
// failing cancels the other; context cancellation performs a graceful stop.
func (w *Worker) Run(ctx context.Context) error {
	if w == nil {
		return errors.New("projection: worker is nil")
	}
	if ctx == nil {
		ctx = context.Background()
	}
	runCtx, cancel := context.WithCancel(ctx)
	defer cancel()
	server := &http.Server{Addr: w.addr, Handler: w.mux}
	errCh := make(chan error, 2)
	go func() {
		err := server.ListenAndServe()
		if errors.Is(err, http.ErrServerClosed) {
			err = nil
		}
		errCh <- err
	}()
	go func() { errCh <- w.runner.Run(runCtx) }()

	first := <-errCh
	cancel()
	shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer shutdownCancel()
	_ = server.Shutdown(shutdownCtx)
	second := <-errCh
	if first != nil && !errors.Is(first, context.Canceled) && !errors.Is(first, context.DeadlineExceeded) {
		return fmt.Errorf("projection: worker: %w", first)
	}
	return second
}
