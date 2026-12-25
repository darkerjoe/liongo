// +----------------------------------------------------------------------
// | darkerjoe [ TheNightGaveMeBlackEyes,ButIUseThemToSearchForLight ]
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Author: darkerjoe <xujoehall@gmail.com> | <gzxuchao@163.com>
// +----------------------------------------------------------------------
// | Description: MySQL-backed event stream/outbox
// +----------------------------------------------------------------------
package eventstore

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"regexp"
	"strings"
	"time"

	"github.com/darkerjoe/liongo/core"
	"github.com/darkerjoe/liongo/ddd/event"
)

const defaultMySQLTable = "ddd_event_stream"

var tablePattern = regexp.MustCompile(`^[A-Za-z0-9_]+$`)

// SQL executor interface implemented by the framework SQL drivers. The core.Db
// interface intentionally does not expose raw SQL, while the event stream needs
// transaction-aware SQL for locking and ordered reads.
type sqlExecutor interface {
	ExecContext(ctx context.Context, query string, args ...any) (sql.Result, error)
	QueryContext(ctx context.Context, query string, args ...any) (*sql.Rows, error)
	QueryRowContext(ctx context.Context, query string, args ...any) *sql.Row
}

// MySQL is a DB-backed event stream/outbox implementation.
type MySQL struct {
	db    core.Db
	table string
}

var _ Store = (*MySQL)(nil)

// NewMySQL creates a MySQL event stream. The table must already exist; use the
// migration under ops/migrations/event.
func NewMySQL(db core.Db, table string) (*MySQL, error) {
	if db == nil || db.DB() == nil {
		return nil, fmt.Errorf("eventstore: db is nil")
	}
	if table == "" {
		table = defaultMySQLTable
	}
	if !tablePattern.MatchString(table) {
		return nil, fmt.Errorf("eventstore: invalid table %q", table)
	}
	return &MySQL{db: db, table: table}, nil
}

// Append appends a batch atomically. If tx is nil the store opens its own
// transaction; callers persisting an aggregate should pass the repository
// transaction so aggregate and events commit together.
func (s *MySQL) Append(ctx context.Context, tx core.Db, stream string, expectedVersion int64, events []event.Envelope) ([]event.Record, error) {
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

func (s *MySQL) appendInTx(ctx context.Context, tx core.Db, stream string, expectedVersion int64, events []event.Envelope) ([]event.Record, error) {
	exec, err := executorFor(tx)
	if err != nil {
		return nil, err
	}
	table := quoteTable(s.table)

	var current int64
	if err := exec.QueryRowContext(ctx,
		"SELECT COALESCE(MAX(stream_version), 0) FROM "+table+" WHERE `stream` = ?",
		stream,
	).Scan(&current); err != nil {
		return nil, fmt.Errorf("eventstore: read current stream version: %w", err)
	}
	if current != expectedVersion {
		return nil, fmt.Errorf("%w: stream %q expected %d, current %d", ErrVersionConflict, stream, expectedVersion, current)
	}

	records := make([]event.Record, 0, len(events))
	now := time.Now().UTC()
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
		result, err := exec.ExecContext(ctx, "INSERT INTO "+table+
			" (`event_id`, `stream`, `stream_version`, `root_id`, `root_type`, `root_version`, `event_type`, `schema_version`, `payload`, `metadata`, `occurred_at`, `created_at`)"+
			" VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)",
			envelope.ID, stream, streamVersion, envelope.RootID, envelope.RootType, envelope.RootVersion,
			envelope.Type, envelope.SchemaVersion, []byte(envelope.Payload), metadata, envelope.OccurredAt.UTC(), now,
		)
		if err != nil {
			return nil, classifyWriteError(stream, streamVersion, err)
		}
		position, err := result.LastInsertId()
		if err != nil {
			return nil, fmt.Errorf("eventstore: read inserted position: %w", err)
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
func (s *MySQL) Read(ctx context.Context, fromPosition int64, limit int) ([]event.Record, error) {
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
	rows, err := exec.QueryContext(ctx, "SELECT `position`, `event_id`, `stream`, `stream_version`, `root_id`, `root_type`, `root_version`, `event_type`, `schema_version`, `payload`, `metadata`, `occurred_at` FROM "+quoteTable(s.table)+" WHERE `position` > ? ORDER BY `position` ASC LIMIT ?", fromPosition, limit)
	if err != nil {
		return nil, fmt.Errorf("eventstore: read events: %w", err)
	}
	defer rows.Close()
	return scanRecords(rows)
}

// ReadStream returns records strictly after fromVersion, ordered by stream version.
func (s *MySQL) ReadStream(ctx context.Context, stream string, fromVersion int64, limit int) ([]event.Record, error) {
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
	rows, err := exec.QueryContext(ctx, "SELECT `position`, `event_id`, `stream`, `stream_version`, `root_id`, `root_type`, `root_version`, `event_type`, `schema_version`, `payload`, `metadata`, `occurred_at` FROM "+quoteTable(s.table)+" WHERE `stream` = ? AND `stream_version` > ? ORDER BY `stream_version` ASC LIMIT ?", stream, fromVersion, limit)
	if err != nil {
		return nil, fmt.Errorf("eventstore: read stream: %w", err)
	}
	defer rows.Close()
	return scanRecords(rows)
}

func scanRecords(rows *sql.Rows) ([]event.Record, error) {
	records := make([]event.Record, 0)
	for rows.Next() {
		var (
			record      event.Record
			payload     []byte
			metadata    []byte
			schema      int
			rootVersion int64
		)
		if err := rows.Scan(
			&record.Position,
			&record.ID,
			&record.Stream,
			&record.StreamVersion,
			&record.RootID,
			&record.RootType,
			&rootVersion,
			&record.Type,
			&schema,
			&payload,
			&metadata,
			&record.OccurredAt,
		); err != nil {
			return nil, fmt.Errorf("eventstore: scan event: %w", err)
		}
		record.Envelope.RootVersion = rootVersion
		record.Envelope.SchemaVersion = schema
		record.Envelope.Payload = append(json.RawMessage(nil), payload...)
		if len(metadata) > 0 && string(metadata) != "null" {
			if err := json.Unmarshal(metadata, &record.Envelope.Metadata); err != nil {
				return nil, fmt.Errorf("eventstore: decode metadata: %w", err)
			}
		}
		records = append(records, record)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("eventstore: iterate events: %w", err)
	}
	return records, nil
}

func executorFor(db core.Db) (sqlExecutor, error) {
	exec, ok := db.(sqlExecutor)
	if !ok {
		return nil, ErrUnsupportedStore
	}
	return exec, nil
}

func quoteTable(table string) string {
	return "`" + table + "`"
}

func classifyWriteError(stream string, streamVersion int64, err error) error {
	message := strings.ToLower(err.Error())
	if strings.Contains(message, "duplicate") {
		if strings.Contains(message, "event_id") {
			return fmt.Errorf("%w: %v", ErrDuplicateEvent, err)
		}
		return fmt.Errorf("%w: stream %q version %d: %v", ErrVersionConflict, stream, streamVersion, err)
	}
	return fmt.Errorf("eventstore: append event: %w", err)
}
