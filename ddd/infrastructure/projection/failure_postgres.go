// +----------------------------------------------------------------------
// | darkerjoe [ TheNightGaveMeBlackEyes,ButIUseThemToSearchForLight ]
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Author: darkerjoe <xujoehall@gmail.com> | <gzxuchao@163.com>
// +----------------------------------------------------------------------
// | Description: PostgreSQL projection failure store
// +----------------------------------------------------------------------
package projection

import (
	"context"
	"fmt"
	"time"

	"github.com/darkerjoe/liongo/core"
	"github.com/darkerjoe/liongo/internal/x/sqlx"
)

// PostgresFailures stores failed projection events in PostgreSQL.
type PostgresFailures struct {
	db    core.Db
	table string
}

var _ FailureStore = (*PostgresFailures)(nil)

// NewPostgresFailures creates a failure store. The table must already exist;
// use ops/migrations/event/postgres/003_projection_failures.up.sql.
func NewPostgresFailures(db core.Db, table string) (*PostgresFailures, error) {
	if db == nil || db.DB() == nil {
		return nil, fmt.Errorf("projection: db is nil")
	}
	if table == "" {
		table = defaultFailureTable
	}
	if !checkpointIdentifier.MatchString(table) {
		return nil, fmt.Errorf("projection: invalid failure table %q", table)
	}
	return &PostgresFailures{db: db, table: table}, nil
}

func (s *PostgresFailures) executor(tx core.Db) (sqlx.Executor, error) {
	if tx == nil {
		tx = s.db
	}
	return sqlExecutor(tx)
}

// Record stores or updates a failure for the same projection/position.
func (s *PostgresFailures) Record(ctx context.Context, tx core.Db, failure Failure) error {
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
	_, err = exec.ExecContext(ctx, `INSERT INTO "`+s.table+`" ("projection", "position", "event_id", "attempts", "error", "failed_at") VALUES ($1, $2, $3, $4, $5, $6) ON CONFLICT ("projection", "position") DO UPDATE SET "event_id" = EXCLUDED."event_id", "attempts" = EXCLUDED."attempts", "error" = EXCLUDED."error", "failed_at" = EXCLUDED."failed_at"`, failure.Projection, failure.Position, failure.EventID, failure.Attempts, failure.Error, failure.FailedAt)
	if err != nil {
		return fmt.Errorf("projection: record failure: %w", err)
	}
	return nil
}

// List returns failures for one projection ordered by position.
func (s *PostgresFailures) List(ctx context.Context, projection string, limit int) ([]Failure, error) {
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
	rows, err := exec.QueryContext(ctx, `SELECT "projection", "position", "event_id", "attempts", "error", "failed_at" FROM "`+s.table+`" WHERE "projection" = $1 ORDER BY "position" ASC LIMIT $2`, projection, limit)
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
func (s *PostgresFailures) Clear(ctx context.Context, projection string, position int64) error {
	if ctx == nil {
		ctx = context.Background()
	}
	exec, err := s.executor(nil)
	if err != nil {
		return err
	}
	_, err = exec.ExecContext(ctx, `DELETE FROM "`+s.table+`" WHERE "projection" = $1 AND "position" = $2`, projection, position)
	if err != nil {
		return fmt.Errorf("projection: clear failure: %w", err)
	}
	return nil
}

// Count returns the number of failure records for a projection.
func (s *PostgresFailures) Count(ctx context.Context, projection string) (int64, error) {
	if ctx == nil {
		ctx = context.Background()
	}
	exec, err := s.executor(nil)
	if err != nil {
		return 0, err
	}
	var count int64
	if err := exec.QueryRowContext(ctx, `SELECT COUNT(*) FROM "`+s.table+`" WHERE "projection" = $1`, projection).Scan(&count); err != nil {
		return 0, fmt.Errorf("projection: count failures: %w", err)
	}
	return count, nil
}

// ClearAll removes every failure record for a projection.
func (s *PostgresFailures) ClearAll(ctx context.Context, projection string) error {
	if ctx == nil {
		ctx = context.Background()
	}
	exec, err := s.executor(nil)
	if err != nil {
		return err
	}
	if _, err := exec.ExecContext(ctx, `DELETE FROM "`+s.table+`" WHERE "projection" = $1`, projection); err != nil {
		return fmt.Errorf("projection: clear failures: %w", err)
	}
	return nil
}
