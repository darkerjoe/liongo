// +----------------------------------------------------------------------
// | darkerjoe [ TheNightGaveMeBlackEyes,ButIUseThemToSearchForLight ]
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Author: darkerjoe <xujoehall@gmail.com> | <gzxuchao@163.com>
// +----------------------------------------------------------------------
// | Description: Project-facing DDD stack assembly helpers
// +----------------------------------------------------------------------
package bootstrap

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/darkerjoe/liongo/core"
	"github.com/darkerjoe/liongo/ddd/application/command"
	appprojection "github.com/darkerjoe/liongo/ddd/application/projection"
	"github.com/darkerjoe/liongo/ddd/application/query"
	"github.com/darkerjoe/liongo/ddd/application/readmodel"
	"github.com/darkerjoe/liongo/ddd/domain/event"
	"github.com/darkerjoe/liongo/ddd/infrastructure/eventstore"
	"github.com/darkerjoe/liongo/ddd/infrastructure/projection"
	"github.com/darkerjoe/liongo/ddd/infrastructure/repository"
	"github.com/darkerjoe/liongo/internal/db/memory"
)

// Options configures a DDD stack. RepositoryTable is required only when the
// caller wants a repository; Projection is required only for a projector.
type Options struct {
	RepositoryTable string
	Pid             string
	EventTable      string
	CheckpointTable string
	FailureTable    string
	Projection      appprojection.Projection
	Upcasters       []event.Upcaster
	FailurePolicy   projection.FailurePolicy
	BatchSize       int
	MaxAttempts     int
	Backoff         time.Duration
	PollInterval    time.Duration
	LeaseTTL        time.Duration
	Owner           string
	Schema          []string
	// Metrics enables Projector gauges and automatic Command/Query metrics
	// middleware when non-nil. Optional.
	Metrics core.Metrics
	// Tracer enables automatic Command/Query tracing middleware when non-nil.
	Tracer            core.Tracer
	CommandMiddleware []command.Middleware
	QueryMiddleware   []query.Middleware
}

// Stack is a project-facing set of commonly used DDD objects. It is optional;
// callers can still construct the lower-level objects directly.
type Stack struct {
	DB          core.Db
	EventStore  eventstore.Store
	Checkpoints projection.CheckpointStore
	Failures    projection.FailureStore
	Repository  *repository.RepositoryFactory
	Projector   *projection.Projector
	Commands    *command.Dispatcher
	Queries     *query.Dispatcher
	ReadModels  *readmodel.Registry
}

// NewMemoryStack creates an isolated in-memory DDD stack. Repositories use an
// in-memory event stream/checkpoint/failure store; no external database is
// needed.
func NewMemoryStack(opts Options) (*Stack, error) {
	db, err := memory.New(nil)
	if err != nil {
		return nil, err
	}
	if err := applySchema(db, opts.Schema); err != nil {
		_ = db.Close()
		return nil, err
	}
	return build(db, eventstore.NewMemory(), projection.NewMemoryCheckpoints(), projection.NewMemoryFailures(), opts)
}

// NewStack creates a stack over an existing database. The event, checkpoint
// and failure tables must already exist for SQL-backed stores; use
// NewMemoryStack when no database is available.
func NewStack(db core.Db, opts Options) (*Stack, error) {
	if db == nil {
		return nil, fmt.Errorf("bootstrap: db is nil")
	}
	if err := applySchema(db, opts.Schema); err != nil {
		return nil, err
	}
	dialect := ""
	if namer, ok := db.(interface{ DialectName() string }); ok {
		dialect = namer.DialectName()
	}
	var (
		store       eventstore.Store
		checkpoints projection.CheckpointStore
		failures    projection.FailureStore
		err         error
	)
	switch dialect {
	case "mysql":
		store, err = eventstore.NewMySQL(db, opts.EventTable)
		if err == nil {
			checkpoints, err = projection.NewMySQLCheckpoints(db, opts.CheckpointTable)
		}
		if err == nil {
			failures, err = projection.NewMySQLFailures(db, opts.FailureTable)
		}
	case "postgres":
		store, err = eventstore.NewPostgres(db, opts.EventTable)
		if err == nil {
			checkpoints, err = projection.NewPostgresCheckpoints(db, opts.CheckpointTable)
		}
		if err == nil {
			failures, err = projection.NewPostgresFailures(db, opts.FailureTable)
		}
	case "sqlite":
		store, err = eventstore.NewSQLite(db, opts.EventTable)
		if err == nil {
			checkpoints, err = projection.NewSQLiteCheckpoints(db, opts.CheckpointTable)
		}
		if err == nil {
			failures, err = projection.NewSQLiteFailures(db, opts.FailureTable)
		}
	case "sqlserver":
		store, err = eventstore.NewSQLServer(db, opts.EventTable)
		if err == nil {
			checkpoints, err = projection.NewSQLServerCheckpoints(db, opts.CheckpointTable)
		}
		if err == nil {
			failures, err = projection.NewSQLServerFailures(db, opts.FailureTable)
		}
	default:
		return nil, fmt.Errorf("bootstrap: unsupported db dialect %q", dialect)
	}
	if err != nil {
		return nil, err
	}
	return build(db, store, checkpoints, failures, opts)
}

func build(db core.Db, store eventstore.Store, checkpoints projection.CheckpointStore, failures projection.FailureStore, opts Options) (*Stack, error) {
	commandMiddleware := append([]command.Middleware(nil), opts.CommandMiddleware...)
	queryMiddleware := append([]query.Middleware(nil), opts.QueryMiddleware...)
	if opts.Metrics != nil {
		commandMiddleware = append(commandMiddleware, command.MetricsMiddleware(opts.Metrics))
		queryMiddleware = append(queryMiddleware, query.MetricsMiddleware(opts.Metrics))
	}
	if opts.Tracer != nil {
		commandMiddleware = append(commandMiddleware, command.TraceMiddleware(opts.Tracer))
		queryMiddleware = append(queryMiddleware, query.TraceMiddleware(opts.Tracer))
	}
	stack := &Stack{
		DB: db, EventStore: store, Checkpoints: checkpoints, Failures: failures,
		Commands: command.NewDispatcher(commandMiddleware...), Queries: query.NewDispatcher(queryMiddleware...), ReadModels: readmodel.NewRegistry(),
	}
	if opts.RepositoryTable != "" {
		stack.Repository = repository.NewRepositoryFactory(db, opts.RepositoryTable)
		if opts.Pid != "" {
			stack.Repository.Pid = opts.Pid
		}
		stack.Repository.EventStore = store
		stack.Repository.Checkpoints = checkpoints
	}
	if opts.Projection != nil {
		projector, err := projection.NewProjector(projection.Options{
			Store: store, Projection: opts.Projection, Checkpoints: checkpoints, Failures: failures,
			Upcasters: opts.Upcasters, FailurePolicy: opts.FailurePolicy, Metrics: opts.Metrics, DB: db,
			BatchSize: opts.BatchSize, PollInterval: opts.PollInterval,
			MaxAttempts: opts.MaxAttempts, Backoff: opts.Backoff,
			LeaseTTL: opts.LeaseTTL, Owner: opts.Owner,
		})
		if err != nil {
			return nil, err
		}
		stack.Projector = projector
		if err := stack.ReadModels.Register(readmodel.Registration{Projection: opts.Projection, Consistency: readmodel.Asynchronous}); err != nil {
			return nil, err
		}
	}
	return stack, nil
}

func applySchema(db core.Db, statements []string) error {
	for _, statement := range statements {
		if strings.TrimSpace(statement) == "" {
			continue
		}
		if _, err := db.DB().Exec(statement); err != nil {
			return fmt.Errorf("bootstrap: schema: %w", err)
		}
	}
	return nil
}

// Rebuild clears and rewinds the configured projector read model.
func (s *Stack) Rebuild(ctx context.Context) error {
	if s == nil || s.Projector == nil {
		return fmt.Errorf("bootstrap: projector is not configured")
	}
	return s.Projector.Rebuild(ctx)
}

// ReplayFailure rewinds the configured projector to its first failure.
func (s *Stack) ReplayFailure(ctx context.Context) (int64, error) {
	if s == nil || s.Projector == nil {
		return 0, fmt.Errorf("bootstrap: projector is not configured")
	}
	return s.Projector.ReplayFailure(ctx)
}

// RunProjector runs the configured projector until the context is cancelled or
// it fails.
func (s *Stack) RunProjector(ctx context.Context) error {
	if s == nil || s.Projector == nil {
		return fmt.Errorf("bootstrap: projector is not configured")
	}
	if ctx == nil {
		ctx = context.Background()
	}
	return s.Projector.Run(ctx)
}

// Close closes the stack database.
func (s *Stack) Close() error {
	if s == nil || s.DB == nil {
		return nil
	}
	return s.DB.Close()
}
