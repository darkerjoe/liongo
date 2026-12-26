// +----------------------------------------------------------------------
// | darkerjoe [ TheNightGaveMeBlackEyes,ButIUseThemToSearchForLight ]
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Author: darkerjoe <xujoehall@gmail.com> | <gzxuchao@163.com>
// +----------------------------------------------------------------------
// | Description: SQL Server projection failure store
// +----------------------------------------------------------------------
package projection

import (
	"context"
	"fmt"
	"time"

	"github.com/darkerjoe/liongo/core"
	"github.com/darkerjoe/liongo/internal/x/sqlx"
)

// SQLServerFailures stores failed projection events in SQL Server.
type SQLServerFailures struct {
	db    core.Db
	table string
}

var _ FailureStore = (*SQLServerFailures)(nil)

// NewSQLServerFailures creates a failure store. The table must already exist;
// use ops/migrations/event/sqlserver/003_projection_failures.up.sql.
func NewSQLServerFailures(db core.Db, table string) (*SQLServerFailures, error) {
	if db == nil || db.DB() == nil {
		return nil, fmt.Errorf("projection: db is nil")
	}
	if table == "" {
		table = defaultFailureTable
	}
	if !checkpointIdentifier.MatchString(table) {
		return nil, fmt.Errorf("projection: invalid failure table %q", table)
	}
	return &SQLServerFailures{db: db, table: table}, nil
}

func (s *SQLServerFailures) executor(tx core.Db) (sqlx.Executor, error) {
	if tx == nil {
		tx = s.db
	}
	return sqlExecutor(tx)
}

// Record stores or updates a failure for the same projection/position.
func (s *SQLServerFailures) Record(ctx context.Context, tx core.Db, failure Failure) error {
	if ctx == nil {
		ctx = context.Background()
	}
	if failure.FailedAt.IsZero() {
		failure.FailedAt = time.Now().UTC()
	}
	if err := validateFailure(failure); err != nil {
		return err
	}
	exec, err := s.executor(tx)
	if err != nil {
		return err
	}
	query, err := sqlServerQuery(`MERGE INTO [` + s.table + `] WITH (HOLDLOCK) AS target
USING (SELECT ? AS [projection], ? AS [position], ? AS [event_id], ? AS [attempts], ? AS [error], ? AS [failed_at]) AS source
ON target.[projection] = source.[projection] AND target.[position] = source.[position]
WHEN MATCHED THEN UPDATE SET target.[event_id] = source.[event_id], target.[attempts] = source.[attempts], target.[error] = source.[error], target.[failed_at] = source.[failed_at]
WHEN NOT MATCHED THEN INSERT ([projection], [position], [event_id], [attempts], [error], [failed_at]) VALUES (source.[projection], source.[position], source.[event_id], source.[attempts], source.[error], source.[failed_at]);`)
	if err != nil {
		return err
	}
	if _, err := exec.ExecContext(ctx, query, failure.Projection, failure.Position, failure.EventID, failure.Attempts, failure.Error, failure.FailedAt); err != nil {
		return fmt.Errorf("projection: record failure: %w", err)
	}
	return nil
}

// List returns failures for one projection ordered by position.
func (s *SQLServerFailures) List(ctx context.Context, projection string, limit int) ([]Failure, error) {
	if ctx == nil {
		ctx = context.Background()
	}
	if limit <= 0 {
		limit = 100
	}
	exec, err := s.executor(nil)
	if err != nil {
		return nil, err
	}
	query, err := sqlServerQuery("SELECT [projection], [position], [event_id], [attempts], [error], [failed_at] FROM [" + s.table + "] WHERE [projection] = ? ORDER BY [position] ASC OFFSET 0 ROWS FETCH NEXT ? ROWS ONLY")
	if err != nil {
		return nil, err
	}
	rows, err := exec.QueryContext(ctx, query, projection, limit)
	if err != nil {
		return nil, fmt.Errorf("projection: list failures: %w", err)
	}
	defer rows.Close()
	out := make([]Failure, 0)
	for rows.Next() {
		var failure Failure
		if err := rows.Scan(&failure.Projection, &failure.Position, &failure.EventID, &failure.Attempts, &failure.Error, &failure.FailedAt); err != nil {
			return nil, fmt.Errorf("projection: scan failure: %w", err)
		}
		out = append(out, failure)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("projection: iterate failures: %w", err)
	}
	return out, nil
}

// Clear removes one failure record.
func (s *SQLServerFailures) Clear(ctx context.Context, projection string, position int64) error {
	if ctx == nil {
		ctx = context.Background()
	}
	exec, err := s.executor(nil)
	if err != nil {
		return err
	}
	query, err := sqlServerQuery("DELETE FROM [" + s.table + "] WHERE [projection] = ? AND [position] = ?")
	if err != nil {
		return err
	}
	if _, err := exec.ExecContext(ctx, query, projection, position); err != nil {
		return fmt.Errorf("projection: clear failure: %w", err)
	}
	return nil
}

// Count returns the number of failure records for a projection.
func (s *SQLServerFailures) Count(ctx context.Context, projection string) (int64, error) {
	if ctx == nil {
		ctx = context.Background()
	}
	exec, err := s.executor(nil)
	if err != nil {
		return 0, err
	}
	query, err := sqlServerQuery("SELECT COUNT(*) FROM [" + s.table + "] WHERE [projection] = ?")
	if err != nil {
		return 0, err
	}
	var count int64
	if err := exec.QueryRowContext(ctx, query, projection).Scan(&count); err != nil {
		return 0, fmt.Errorf("projection: count failures: %w", err)
	}
	return count, nil
}

// ClearAll removes every failure record for a projection.
func (s *SQLServerFailures) ClearAll(ctx context.Context, projection string) error {
	if ctx == nil {
		ctx = context.Background()
	}
	exec, err := s.executor(nil)
	if err != nil {
		return err
	}
	query, err := sqlServerQuery("DELETE FROM [" + s.table + "] WHERE [projection] = ?")
	if err != nil {
		return err
	}
	if _, err := exec.ExecContext(ctx, query, projection); err != nil {
		return fmt.Errorf("projection: clear failures: %w", err)
	}
	return nil
}
