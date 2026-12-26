// +----------------------------------------------------------------------
// | darkerjoe [ TheNightGaveMeBlackEyes,ButIUseThemToSearchForLight ]
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Author: darkerjoe <xujoehall@gmail.com> | <gzxuchao@163.com>
// +----------------------------------------------------------------------
// | Description: SQL Server projection checkpoints and leases
// +----------------------------------------------------------------------
package projection

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"github.com/darkerjoe/liongo/core"
	"github.com/darkerjoe/liongo/internal/x/sqlx"
)

// SQLServerCheckpoints is a SQL Server checkpoint/lease store.
type SQLServerCheckpoints struct {
	db    core.Db
	table string
}

var (
	_ CheckpointStore = (*SQLServerCheckpoints)(nil)
	_ LeaseStore      = (*SQLServerCheckpoints)(nil)
)

// NewSQLServerCheckpoints creates a checkpoint store. The table must already
// exist; use ops/migrations/event/sqlserver/002_projection_checkpoints.up.sql.
func NewSQLServerCheckpoints(db core.Db, table string) (*SQLServerCheckpoints, error) {
	if db == nil || db.DB() == nil {
		return nil, fmt.Errorf("projection: db is nil")
	}
	if table == "" {
		table = defaultCheckpointTable
	}
	if !checkpointIdentifier.MatchString(table) {
		return nil, fmt.Errorf("projection: invalid checkpoint table %q", table)
	}
	return &SQLServerCheckpoints{db: db, table: table}, nil
}

func (s *SQLServerCheckpoints) executor(tx core.Db) (sqlx.Executor, error) {
	if tx == nil {
		tx = s.db
	}
	return sqlExecutor(tx)
}

// Load returns the current position; a missing row means zero.
func (s *SQLServerCheckpoints) Load(ctx context.Context, projection string) (int64, error) {
	if ctx == nil {
		ctx = context.Background()
	}
	exec, err := s.executor(nil)
	if err != nil {
		return 0, err
	}
	query, err := sqlServerQuery("SELECT [position] FROM [" + s.table + "] WHERE [projection] = ?")
	if err != nil {
		return 0, err
	}
	var position int64
	err = exec.QueryRowContext(ctx, query, projection).Scan(&position)
	if err == sql.ErrNoRows {
		return 0, nil
	}
	if err != nil {
		return 0, fmt.Errorf("projection: load checkpoint: %w", err)
	}
	return position, nil
}

// Save advances a checkpoint. With a non-empty owner the lease must still
// belong to that owner, otherwise ErrLeaseLost is returned.
func (s *SQLServerCheckpoints) Save(ctx context.Context, tx core.Db, projection string, position int64, owner string) error {
	if ctx == nil {
		ctx = context.Background()
	}
	if position < 0 {
		return ErrInvalidPosition
	}
	exec, err := s.executor(tx)
	if err != nil {
		return err
	}
	now := time.Now().UTC()
	if owner != "" {
		query, err := sqlServerQuery("UPDATE [" + s.table + "] SET [position] = CASE WHEN ? > [position] THEN ? ELSE [position] END, [updated_at] = ? WHERE [projection] = ? AND [lease_owner] = ?")
		if err != nil {
			return err
		}
		result, err := exec.ExecContext(ctx, query, position, position, now, projection, owner)
		if err != nil {
			return fmt.Errorf("projection: advance checkpoint: %w", err)
		}
		affected, err := result.RowsAffected()
		if err != nil {
			return fmt.Errorf("projection: checkpoint rows: %w", err)
		}
		if affected == 0 {
			return ErrLeaseLost
		}
		return nil
	}
	query, err := sqlServerQuery(`MERGE INTO [` + s.table + `] WITH (HOLDLOCK) AS target
USING (SELECT ? AS [projection], ? AS [position], ? AS [updated_at]) AS source
ON target.[projection] = source.[projection]
WHEN MATCHED THEN UPDATE SET target.[position] = CASE WHEN source.[position] > target.[position] THEN source.[position] ELSE target.[position] END, target.[updated_at] = source.[updated_at]
WHEN NOT MATCHED THEN INSERT ([projection], [position], [lease_owner], [lease_until], [updated_at]) VALUES (source.[projection], source.[position], '', NULL, source.[updated_at]);`)
	if err != nil {
		return err
	}
	if _, err := exec.ExecContext(ctx, query, projection, position, now); err != nil {
		return fmt.Errorf("projection: save checkpoint: %w", err)
	}
	return nil
}

// Reset sets a projection checkpoint back to zero for replay/rebuild.
func (s *SQLServerCheckpoints) Reset(ctx context.Context, projection string) error {
	return s.Rewind(ctx, projection, 0)
}

// Rewind moves a projection checkpoint backward and clears its lease.
func (s *SQLServerCheckpoints) Rewind(ctx context.Context, projection string, position int64) error {
	return s.rewind(ctx, nil, projection, position)
}

// RewindTx moves a checkpoint inside the rebuild transaction.
func (s *SQLServerCheckpoints) RewindTx(ctx context.Context, tx core.Db, projection string, position int64) error {
	return s.rewind(ctx, tx, projection, position)
}

func (s *SQLServerCheckpoints) rewind(ctx context.Context, tx core.Db, projection string, position int64) error {
	if ctx == nil {
		ctx = context.Background()
	}
	if position < 0 {
		return ErrInvalidPosition
	}
	exec, err := s.executor(tx)
	if err != nil {
		return err
	}
	query, err := sqlServerQuery(`MERGE INTO [` + s.table + `] WITH (HOLDLOCK) AS target
USING (SELECT ? AS [projection], ? AS [position], ? AS [updated_at]) AS source
ON target.[projection] = source.[projection]
WHEN MATCHED THEN UPDATE SET target.[position] = source.[position], target.[lease_owner] = '', target.[lease_until] = NULL, target.[updated_at] = source.[updated_at]
WHEN NOT MATCHED THEN INSERT ([projection], [position], [lease_owner], [lease_until], [updated_at]) VALUES (source.[projection], source.[position], '', NULL, source.[updated_at]);`)
	if err != nil {
		return err
	}
	if _, err := exec.ExecContext(ctx, query, projection, position, time.Now().UTC()); err != nil {
		return fmt.Errorf("projection: rewind checkpoint: %w", err)
	}
	return nil
}

// Claim obtains or renews a lease if no other live owner holds it.
func (s *SQLServerCheckpoints) Claim(ctx context.Context, projection, owner string, ttl time.Duration) (bool, error) {
	if ctx == nil {
		ctx = context.Background()
	}
	if owner == "" || ttl <= 0 {
		return false, ErrInvalidLease
	}
	exec, err := s.executor(nil)
	if err != nil {
		return false, err
	}
	now := time.Now().UTC()
	until := now.Add(ttl)
	create, err := sqlServerQuery(`MERGE INTO [` + s.table + `] WITH (HOLDLOCK) AS target
USING (SELECT ? AS [projection], ? AS [updated_at]) AS source
ON target.[projection] = source.[projection]
WHEN NOT MATCHED THEN INSERT ([projection], [position], [lease_owner], [lease_until], [updated_at]) VALUES (source.[projection], 0, '', NULL, source.[updated_at]);`)
	if err != nil {
		return false, err
	}
	if _, err := exec.ExecContext(ctx, create, projection, now); err != nil {
		return false, fmt.Errorf("projection: ensure checkpoint row: %w", err)
	}
	query, err := sqlServerQuery("UPDATE [" + s.table + "] SET [lease_owner] = ?, [lease_until] = ?, [updated_at] = ? WHERE [projection] = ? AND ([lease_owner] = '' OR [lease_owner] = ? OR [lease_until] IS NULL OR [lease_until] < ?)")
	if err != nil {
		return false, err
	}
	result, err := exec.ExecContext(ctx, query, owner, until, now, projection, owner, now)
	if err != nil {
		return false, fmt.Errorf("projection: claim lease: %w", err)
	}
	affected, err := result.RowsAffected()
	if err != nil {
		return false, fmt.Errorf("projection: claim rows: %w", err)
	}
	return affected > 0, nil
}

// Release clears the lease when it belongs to owner.
func (s *SQLServerCheckpoints) Release(ctx context.Context, projection, owner string) error {
	if ctx == nil {
		ctx = context.Background()
	}
	exec, err := s.executor(nil)
	if err != nil {
		return err
	}
	query, err := sqlServerQuery("UPDATE [" + s.table + "] SET [lease_owner] = '', [lease_until] = NULL, [updated_at] = ? WHERE [projection] = ? AND [lease_owner] = ?")
	if err != nil {
		return err
	}
	if _, err := exec.ExecContext(ctx, query, time.Now().UTC(), projection, owner); err != nil {
		return fmt.Errorf("projection: release lease: %w", err)
	}
	return nil
}
