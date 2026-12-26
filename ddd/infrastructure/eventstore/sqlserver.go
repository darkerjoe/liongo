// +----------------------------------------------------------------------
// | darkerjoe [ TheNightGaveMeBlackEyes,ButIUseThemToSearchForLight ]
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Author: darkerjoe <xujoehall@gmail.com> | <gzxuchao@163.com>
// +----------------------------------------------------------------------
// | Description: SQL Server-backed event stream/outbox operations
// +----------------------------------------------------------------------
package eventstore

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/darkerjoe/liongo/core"
	"github.com/darkerjoe/liongo/dbkit"
	"github.com/darkerjoe/liongo/ddd/domain/event"
)

const defaultSQLServerTable = "ddd_event_stream"

// SQLServer is a SQL Server-backed event stream/outbox implementation.
type SQLServer struct {
	db    core.Db
	table string
}

var _ Store = (*SQLServer)(nil)

// NewSQLServer creates a SQL Server event stream. The table must already
// exist; use the migration under ops/migrations/event/sqlserver.
func NewSQLServer(db core.Db, table string) (*SQLServer, error) {
	if db == nil || db.DB() == nil {
		return nil, fmt.Errorf("eventstore: db is nil")
	}
	if table == "" {
		table = defaultSQLServerTable
	}
	if !tablePattern.MatchString(table) {
		return nil, fmt.Errorf("eventstore: invalid table %q", table)
	}
	return &SQLServer{db: db, table: table}, nil
}

func sqlServerQuery(query string) (string, error) {
	return dbkit.Rebind(query, dbkit.SQLServerDialect{})
}

// CurrentVersion returns the latest stream version, or zero for a new stream.
func (s *SQLServer) CurrentVersion(ctx context.Context, stream string) (int64, error) {
	ctx = normalizeContext(ctx)
	if err := ctx.Err(); err != nil {
		return 0, err
	}
	if !streamPattern.MatchString(stream) {
		return 0, fmt.Errorf("%w: %q", ErrInvalidStream, stream)
	}
	exec, err := executorFor(s.db)
	if err != nil {
		return 0, err
	}
	query, err := sqlServerQuery("SELECT COALESCE(MAX(stream_version), 0) FROM [" + s.table + "] WHERE stream = ?")
	if err != nil {
		return 0, err
	}
	var current int64
	if err := exec.QueryRowContext(ctx, query, stream).Scan(&current); err != nil {
		return 0, fmt.Errorf("eventstore: read current stream version: %w", err)
	}
	return current, nil
}

// LatestPosition returns the latest global event position.
func (s *SQLServer) LatestPosition(ctx context.Context) (int64, error) {
	ctx = normalizeContext(ctx)
	if err := ctx.Err(); err != nil {
		return 0, err
	}
	exec, err := executorFor(s.db)
	if err != nil {
		return 0, err
	}
	query, err := sqlServerQuery("SELECT COALESCE(MAX(position), 0) FROM [" + s.table + "]")
	if err != nil {
		return 0, err
	}
	var position int64
	if err := exec.QueryRowContext(ctx, query).Scan(&position); err != nil {
		return 0, fmt.Errorf("eventstore: read latest position: %w", err)
	}
	return position, nil
}

// Append appends a batch atomically. If tx is nil the store opens its own
// transaction; callers persisting an aggregate should pass the repository
// transaction so aggregate and events commit together.
func (s *SQLServer) Append(ctx context.Context, tx core.Db, stream string, expectedVersion int64, events []event.Envelope) ([]event.Record, error) {
	ctx = normalizeContext(ctx)
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if err := validateAppend(stream, expectedVersion, events); err != nil {
		return nil, err
	}
	if tx == nil {
		var records []event.Record
		err := s.db.Transaction(func(tx core.Db) error {
			appended, appendErr := s.appendInTx(ctx, tx, stream, expectedVersion, events)
			if appendErr != nil {
				return appendErr
			}
			records = appended
			return nil
		})
		return records, err
	}
	return s.appendInTx(ctx, tx, stream, expectedVersion, events)
}

func (s *SQLServer) appendInTx(ctx context.Context, tx core.Db, stream string, expectedVersion int64, events []event.Envelope) ([]event.Record, error) {
	exec, err := executorFor(tx)
	if err != nil {
		return nil, err
	}
	table := "[" + s.table + "]"
	currentQuery, err := sqlServerQuery("SELECT COALESCE(MAX(stream_version), 0) FROM " + table + " WHERE stream = ?")
	if err != nil {
		return nil, err
	}
	var current int64
	if err := exec.QueryRowContext(ctx, currentQuery, stream).Scan(&current); err != nil {
		return nil, fmt.Errorf("eventstore: read current stream version: %w", err)
	}
	if current != expectedVersion {
		return nil, fmt.Errorf("%w: stream %q expected %d, current %d", ErrVersionConflict, stream, expectedVersion, current)
	}

	records := make([]event.Record, 0, len(events))
	now := time.Now().UTC()
	insertQuery, err := sqlServerQuery("INSERT INTO " + table +
		" (event_id, stream, stream_version, root_id, root_type, root_version, event_type, schema_version, payload, metadata, occurred_at, created_at)" +
		" OUTPUT INSERTED.position VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)")
	if err != nil {
		return nil, err
	}
	for i := range events {
		envelope := events[i]
		metadata := []byte("{}")
		if len(envelope.Metadata) > 0 {
			metadata, err = json.Marshal(envelope.Metadata)
			if err != nil {
				return nil, fmt.Errorf("eventstore: encode metadata: %w", err)
			}
		}
		streamVersion := expectedVersion + int64(i+1)
		var position int64
		if err := exec.QueryRowContext(ctx, insertQuery,
			envelope.ID, stream, streamVersion, envelope.RootID, envelope.RootType, envelope.RootVersion,
			envelope.Type, envelope.SchemaVersion, string(envelope.Payload), string(metadata), envelope.OccurredAt.UTC(), now,
		).Scan(&position); err != nil {
			return nil, classifyWriteError(stream, streamVersion, err)
		}
		records = append(records, event.Record{
			Position:      position,
			Stream:        stream,
			StreamVersion: streamVersion,
			Envelope:      cloneEnvelope(envelope),
		})
	}
	return records, nil
}

// Read returns records strictly after fromPosition, ordered by global position.
func (s *SQLServer) Read(ctx context.Context, fromPosition int64, limit int) ([]event.Record, error) {
	ctx = normalizeContext(ctx)
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if err := validateRead(fromPosition, limit); err != nil {
		return nil, err
	}
	exec, err := executorFor(s.db)
	if err != nil {
		return nil, err
	}
	query, err := sqlServerQuery("SELECT " + eventSelectColumnsPlain + " FROM [" + s.table + "] WHERE position > ? ORDER BY position ASC OFFSET 0 ROWS FETCH NEXT ? ROWS ONLY")
	if err != nil {
		return nil, err
	}
	rows, err := exec.QueryContext(ctx, query, fromPosition, limit)
	if err != nil {
		return nil, fmt.Errorf("eventstore: read events: %w", err)
	}
	defer rows.Close()
	return scanRecords(rows)
}

// ReadStream returns records strictly after fromVersion, ordered by stream version.
func (s *SQLServer) ReadStream(ctx context.Context, stream string, fromVersion int64, limit int) ([]event.Record, error) {
	ctx = normalizeContext(ctx)
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if !streamPattern.MatchString(stream) {
		return nil, fmt.Errorf("%w: %q", ErrInvalidStream, stream)
	}
	if err := validateRead(fromVersion, limit); err != nil {
		return nil, err
	}
	exec, err := executorFor(s.db)
	if err != nil {
		return nil, err
	}
	query, err := sqlServerQuery("SELECT " + eventSelectColumnsPlain + " FROM [" + s.table + "] WHERE stream = ? AND stream_version > ? ORDER BY stream_version ASC OFFSET 0 ROWS FETCH NEXT ? ROWS ONLY")
	if err != nil {
		return nil, err
	}
	rows, err := exec.QueryContext(ctx, query, stream, fromVersion, limit)
	if err != nil {
		return nil, fmt.Errorf("eventstore: read stream: %w", err)
	}
	defer rows.Close()
	return scanRecords(rows)
}
