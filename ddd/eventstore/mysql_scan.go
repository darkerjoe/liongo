// +----------------------------------------------------------------------
// | darkerjoe [ TheNightGaveMeBlackEyes,ButIUseThemToSearchForLight ]
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Author: darkerjoe <xujoehall@gmail.com> | <gzxuchao@163.com>
// +----------------------------------------------------------------------
// | Description: MySQL event row scanning and SQL helpers
// +----------------------------------------------------------------------
package eventstore

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"regexp"

	"github.com/darkerjoe/liongo/core"
	"github.com/darkerjoe/liongo/ddd/event"
)

const eventSelectColumns = "`position`, `event_id`, `stream`, `stream_version`, `root_id`, `root_type`, `root_version`, `event_type`, `schema_version`, `payload`, `metadata`, `occurred_at`"

var tablePattern = regexp.MustCompile(`^[A-Za-z0-9_]+$`)

// sqlExecutor is implemented by the framework SQL drivers. The core.Db
// interface intentionally does not expose raw SQL, while the event stream needs
// transaction-aware SQL for ordered reads and version checks.
type sqlExecutor interface {
	ExecContext(ctx context.Context, query string, args ...any) (sql.Result, error)
	QueryContext(ctx context.Context, query string, args ...any) (*sql.Rows, error)
	QueryRowContext(ctx context.Context, query string, args ...any) *sql.Row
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
