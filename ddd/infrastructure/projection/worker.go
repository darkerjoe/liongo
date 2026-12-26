// +----------------------------------------------------------------------
// | darkerjoe [ TheNightGaveMeBlackEyes,ButIUseThemToSearchForLight ]
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Author: darkerjoe <xujoehall@gmail.com> | <gzxuchao@163.com>
// +----------------------------------------------------------------------
// | Description: Standalone projection worker with status/health/maintenance
// +----------------------------------------------------------------------
package projection

import (
	"context"
	"crypto/subtle"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"sync"
	"time"
)

// ErrUnknownProjection means no configured projector has the requested name.
var ErrUnknownProjection = errors.New("projection: unknown projection")

// WorkerOptions configures a standalone projection worker.
type WorkerOptions struct {
	Addr       string
	AdminToken string
	// AdminAuthorizer validates maintenance requests. When set, it takes
	// precedence over AdminToken. Typical implementations verify a bearer token
	// and check permissions.
	AdminAuthorizer AdminAuthorizer
	// MaintenanceAuditor records rebuild/replay attempts and results.
	MaintenanceAuditor MaintenanceAuditor
	// MetricsHandler exposes /metrics when supplied (for example a
	// Prometheus registry handler). Optional.
	MetricsHandler http.Handler
	// RebuildOnStart rebuilds every configured projection before starting its
	// runner. Use only when no other worker instance is consuming the same
	// projection.
	RebuildOnStart bool
	// AutoReplay attempts to rewind the first failed projection and restart the
	// runner after a runner failure. Intended for transient infrastructure
	// failures; the Projection must be idempotent.
	AutoReplay bool
	// AutoReplayDelay waits before restarting after an automatic replay.
	// Defaults to 5s when AutoReplay is enabled.
	AutoReplayDelay time.Duration
	// DisableHTTP runs the worker as an in-process controller. Use this when
	// the project serves the generic ops/admin handler separately.
	DisableHTTP bool
	// ShutdownTimeout bounds HTTP and projector shutdown. Defaults to 5s.
	ShutdownTimeout time.Duration
}

// Worker runs a projector group in a dedicated process and exposes status,
// health, rebuild and replay endpoints. Applications build their own worker main
// with their concrete projections.
type Worker struct {
	runner             *Runner
	addr               string
	adminToken         string
	adminAuthorizer    AdminAuthorizer
	maintenanceAuditor MaintenanceAuditor
	shutdownTime       time.Duration
	rebuildOnStart     bool
	autoReplay         bool
	autoReplayWait     time.Duration
	disableHTTP        bool
	mux                *http.ServeMux
	maintenance        chan maintenanceRequest
	mu                 sync.Mutex
	running            bool
}

type maintenanceRequest struct {
	kind      string
	name      string
	identity  AdminIdentity
	requestID string
	remote    string
	reply     chan error
}

// NewWorker creates a standalone worker. The address defaults to ":9090".
func NewWorker(projectors []*Projector, addr string) (*Worker, error) {
	return NewWorkerWithOptions(projectors, WorkerOptions{Addr: addr})
}

// NewWorkerWithOptions creates a standalone worker with admin token and
// shutdown timeout options.
func NewWorkerWithOptions(projectors []*Projector, opts WorkerOptions) (*Worker, error) {
	runner, err := NewRunner(projectors...)
	if err != nil {
		return nil, err
	}
	if opts.Addr == "" {
		opts.Addr = ":9090"
	}
	if opts.ShutdownTimeout <= 0 {
		opts.ShutdownTimeout = 5 * time.Second
	}
	if opts.AutoReplay && opts.AutoReplayDelay <= 0 {
		opts.AutoReplayDelay = 5 * time.Second
	}
	worker := &Worker{
		runner: runner, addr: opts.Addr, adminToken: opts.AdminToken,
		adminAuthorizer: opts.AdminAuthorizer, maintenanceAuditor: opts.MaintenanceAuditor,
		shutdownTime: opts.ShutdownTimeout, rebuildOnStart: opts.RebuildOnStart,
		autoReplay: opts.AutoReplay, autoReplayWait: opts.AutoReplayDelay,
		disableHTTP: opts.DisableHTTP,
		mux:         http.NewServeMux(), maintenance: make(chan maintenanceRequest),
	}
	worker.mux.HandleFunc("/healthz", worker.health)
	worker.mux.HandleFunc("/status", worker.status)
	worker.mux.HandleFunc("/rebuild", worker.maintenanceHandler("rebuild"))
	worker.mux.HandleFunc("/replay", worker.maintenanceHandler("replay"))
	if opts.MetricsHandler != nil {
		worker.mux.Handle("/metrics", opts.MetricsHandler)
	}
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

func (w *Worker) maintenanceHandler(kind string) http.HandlerFunc {
	return func(rw http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			rw.Header().Set("Allow", http.MethodPost)
			http.Error(rw, "method not allowed", http.StatusMethodNotAllowed)
			return
		}
		identity, err := w.authorizeAdmin(r)
		if err != nil {
			status := http.StatusInternalServerError
			switch {
			case errors.Is(err, ErrAdminUnauthorized):
				status = http.StatusUnauthorized
			case errors.Is(err, ErrAdminForbidden):
				status = http.StatusForbidden
			}
			http.Error(rw, err.Error(), status)
			return
		}
		var payload struct {
			Projection string `json:"projection"`
		}
		if err := json.NewDecoder(r.Body).Decode(&payload); err != nil || payload.Projection == "" {
			http.Error(rw, "projection is required", http.StatusBadRequest)
			return
		}
		w.mu.Lock()
		running := w.running
		w.mu.Unlock()
		if !running {
			http.Error(rw, "worker is not running", http.StatusServiceUnavailable)
			return
		}
		request := maintenanceRequest{
			kind: kind, name: payload.Projection, identity: identity,
			requestID: r.Header.Get("X-Request-ID"), remote: r.RemoteAddr,
			reply: make(chan error, 1),
		}
		select {
		case w.maintenance <- request:
		case <-r.Context().Done():
			return
		}
		select {
		case err := <-request.reply:
			if err != nil {
				status := http.StatusInternalServerError
				if errors.Is(err, ErrUnknownProjection) {
					status = http.StatusNotFound
				}
				http.Error(rw, err.Error(), status)
				return
			}
		case <-r.Context().Done():
			return
		}
		rw.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(rw).Encode(map[string]string{"status": "ok", "action": kind, "projection": payload.Projection})
	}
}

func (w *Worker) authorizeAdmin(r *http.Request) (AdminIdentity, error) {
	if w.adminAuthorizer != nil {
		return w.adminAuthorizer.AuthorizeAdmin(r.Context(), r)
	}
	if w.adminToken == "" {
		return AdminIdentity{SubjectID: "anonymous", SubjectType: "anonymous"}, nil
	}
	provided := r.Header.Get("X-Admin-Token")
	if subtle.ConstantTimeCompare([]byte(provided), []byte(w.adminToken)) != 1 {
		return AdminIdentity{}, ErrAdminUnauthorized
	}
	return AdminIdentity{SubjectID: "static-admin", SubjectType: "service"}, nil
}

func (w *Worker) auditMaintenance(ctx context.Context, request maintenanceRequest, opErr error) error {
	if w.maintenanceAuditor == nil {
		return nil
	}
	event := MaintenanceEvent{
		APIVersion: "v1", Component: "projection", Name: request.name,
		Projection: request.name, Action: request.kind, Identity: request.identity,
		Success: opErr == nil, Result: "success", RequestID: request.requestID,
		RemoteAddr: request.remote, OccurredAt: time.Now().UTC(),
	}
	if opErr != nil {
		event.Error = opErr.Error()
		event.Result = "failure"
	}
	if err := w.maintenanceAuditor.Record(ctx, event); err != nil {
		return fmt.Errorf("projection: audit maintenance: %w", err)
	}
	return nil
}

func (w *Worker) replayAnyFailure(ctx context.Context) error {
	for _, projector := range w.runner.projectors {
		_, err := projector.ReplayFailure(ctx)
		if err == nil {
			return nil
		}
		if errors.Is(err, ErrNoFailure) {
			continue
		}
		return err
	}
	return ErrNoFailure
}

func waitContext(ctx context.Context, duration time.Duration) error {
	if duration <= 0 {
		return ctx.Err()
	}
	timer := time.NewTimer(duration)
	defer timer.Stop()
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-timer.C:
		return nil
	}
}

func (w *Worker) rebuildAll(ctx context.Context) error {
	for _, projector := range w.runner.projectors {
		if err := projector.Rebuild(ctx); err != nil {
			return fmt.Errorf("projection: rebuild on start %s: %w", projector.name, err)
		}
	}
	return nil
}

func (w *Worker) maintenanceOp(ctx context.Context, request maintenanceRequest) error {
	var target *Projector
	for _, projector := range w.runner.projectors {
		if projector.name == request.name {
			target = projector
			break
		}
	}
	if target == nil {
		return fmt.Errorf("%w: %s", ErrUnknownProjection, request.name)
	}
	switch request.kind {
	case "rebuild":
		return target.Rebuild(ctx)
	case "replay":
		_, err := target.ReplayFailure(ctx)
		return err
	case "clear_failures":
		clearer, ok := target.failures.(FailureClearer)
		if !ok {
			return errors.New("projection: failure store does not support clear")
		}
		return clearer.ClearAll(ctx, target.name)
	default:
		return fmt.Errorf("projection: unknown maintenance action %q", request.kind)
	}
}

// PerformMaintenance routes a maintenance action through the worker
// supervisor. The worker must be running. Generic ops/admin adapters use this
// method for async operations.
func (w *Worker) PerformMaintenance(ctx context.Context, kind, name string) error {
	if w == nil {
		return errors.New("projection: worker is nil")
	}
	if ctx == nil {
		ctx = context.Background()
	}
	w.mu.Lock()
	running := w.running
	w.mu.Unlock()
	if !running {
		return errors.New("projection: worker is not running")
	}
	request := maintenanceRequest{kind: kind, name: name, reply: make(chan error, 1)}
	select {
	case w.maintenance <- request:
	case <-ctx.Done():
		return ctx.Err()
	}
	select {
	case err := <-request.reply:
		return err
	case <-ctx.Done():
		return ctx.Err()
	}
}

// Rebuild performs a projection read-model rebuild through the supervisor.
func (w *Worker) Rebuild(ctx context.Context, name string) error {
	return w.PerformMaintenance(ctx, "rebuild", name)
}

// Replay rewinds to the first recorded failure through the supervisor.
func (w *Worker) Replay(ctx context.Context, name string) error {
	return w.PerformMaintenance(ctx, "replay", name)
}

// ClearFailures clears recorded failures after an explicit admin decision.
func (w *Worker) ClearFailures(ctx context.Context, name string) error {
	return w.PerformMaintenance(ctx, "clear_failures", name)
}

// Run starts the HTTP status and maintenance server and the projector runner.
// Rebuild/replay requests temporarily stop the runner, perform the operation,
// and restart it. Either side failing stops the worker.
func (w *Worker) Run(ctx context.Context) error {
	if w == nil {
		return errors.New("projection: worker is nil")
	}
	if ctx == nil {
		ctx = context.Background()
	}
	if w.rebuildOnStart {
		if err := w.rebuildAll(ctx); err != nil {
			return err
		}
	}
	w.mu.Lock()
	w.running = true
	w.mu.Unlock()
	defer func() {
		w.mu.Lock()
		w.running = false
		w.mu.Unlock()
	}()

	var (
		server    *http.Server
		serverErr <-chan error
	)
	if !w.disableHTTP {
		server = &http.Server{Addr: w.addr, Handler: w.mux}
		errCh := make(chan error, 1)
		serverErr = errCh
		go func() {
			err := server.ListenAndServe()
			if errors.Is(err, http.ErrServerClosed) {
				err = nil
			}
			errCh <- err
		}()
	}
	runCtx, cancel := context.WithCancel(ctx)
	defer cancel()
	runnerDone := make(chan error, 1)
	go func() { runnerDone <- w.runner.Run(runCtx) }()

	stopRunner := func() error {
		cancel()
		return <-runnerDone
	}
	shutdown := func() {
		if server == nil {
			return
		}
		shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), w.shutdownTime)
		defer shutdownCancel()
		_ = server.Shutdown(shutdownCtx)
	}
	restartRunner := func() {
		runCtx, cancel = context.WithCancel(ctx)
		runnerDone = make(chan error, 1)
		go func() { runnerDone <- w.runner.Run(runCtx) }()
	}

	for {
		select {
		case <-ctx.Done():
			_ = stopRunner()
			shutdown()
			return ctx.Err()
		case err := <-serverErr:
			_ = stopRunner()
			return err
		case err := <-runnerDone:
			if w.autoReplay && ctx.Err() == nil {
				replayErr := w.replayAnyFailure(ctx)
				if replayErr == nil {
					if waitErr := waitContext(ctx, w.autoReplayWait); waitErr != nil {
						shutdown()
						return waitErr
					}
					restartRunner()
					continue
				}
				if !errors.Is(replayErr, ErrNoFailure) {
					shutdown()
					return errors.Join(err, replayErr)
				}
			}
			shutdown()
			return err
		case request := <-w.maintenance:
			runnerErr := stopRunner()
			if runnerErr != nil && !errors.Is(runnerErr, context.Canceled) && !errors.Is(runnerErr, context.DeadlineExceeded) {
				request.reply <- runnerErr
				shutdown()
				return runnerErr
			}
			opErr := w.maintenanceOp(ctx, request)
			auditErr := w.auditMaintenance(ctx, request, opErr)
			resultErr := errors.Join(opErr, auditErr)
			request.reply <- resultErr
			if resultErr != nil {
				shutdown()
				return resultErr
			}
			restartRunner()
		}
	}
}
