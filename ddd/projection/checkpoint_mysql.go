// +----------------------------------------------------------------------
// | darkerjoe [ TheNightGaveMeBlackEyes,ButIUseThemToSearchForLight ]
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Author: darkerjoe <xujoehall@gmail.com> | <gzxuchao@163.com>
// +----------------------------------------------------------------------
// | Description: MySQL projection checkpoints and leases
// +----------------------------------------------------------------------
package projection

import (
	"context"
	"database/sql"
	"fmt"
	"regexp"
	"time"

	"github.com/darkerjoe/liongo/core"
	"github.com/darkerjoe/liongo/internal/x/sqlx"
)

const defaultCheckpointTable = "ddd_projection_checkpoints"

var checkpointIdentifier = regexp.MustCompile(`^[A-Za-z0-9_]+$`)

// MySQLCheckpoints is a MySQL checkpoint/lease store.
type MySQLCheckpoints struct {
	db    core.Db
	table string
}

var (
	_ CheckpointStore = (*MySQLCheckpoints)(nil)
	_ LeaseStore      = (*MySQLCheckpoints)(nil)
)

// NewMySQLCheckpoints creates a checkpoint store. The table must already exist;
// use ops/migrations/event/002_projection_checkpoints.up.sql.
func NewMySQLCheckpoints(db core.Db, table string) (*MySQLCheckpoints, error) {
	if db == nil || db.DB() == nil {
		return nil, fmt.Errorf("projection: db is nil")
	}
	if table == "" {
		table = defaultCheckpointTable
	}
	if !checkpointIdentifier.MatchString(table) {
		return nil, fmt.Errorf("projection: invalid checkpoint table %q", table)
	}
	return &MySQLCheckpoints{db: db, table: table}, nil
}

func (s *MySQLCheckpoints) executor(tx core.Db) (sqlx.Executor, error) {
	if tx == nil {
		tx = s.db
	}
	exec, ok := sqlx.ExecutorFor(tx)
	if !ok {
		return nil, fmt.Errorf("projection: db driver does not support transaction-aware SQL")
	}
	return exec, nil
}

// Load returns the current position; a missing row means zero.
func (s *MySQLCheckpoints) Load(ctx context.Context, projection string) (int64, error) {
	if ctx == nil {
		ctx = context.Background()
	}
	exec, err := s.executor(nil)
	if err != nil {
		return 0, err
	}
	var position int64
	err = exec.QueryRowContext(ctx, "SELECT `position` FROM `"+s.table+"` WHERE `projection` = ?", projection).Scan(&position)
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
func (s *MySQLCheckpoints) Save(ctx context.Context, tx core.Db, projection string, position int64, owner string) error {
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
		result, err := exec.ExecContext(ctx, "UPDATE `"+s.table+"` SET `position` = GREATEST(`position`, ?), `updated_at` = ? WHERE `projection` = ? AND `lease_owner` = ?", position, now, projection, owner)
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
	_, err = exec.ExecContext(ctx, "INSERT INTO `"+s.table+"` (`projection`, `position`, `lease_owner`, `lease_until`, `updated_at`) VALUES (?, ?, '', NULL, ?) ON DUPLICATE KEY UPDATE `position` = GREATEST(`position`, VALUES(`position`)), `updated_at` = VALUES(`updated_at`)", projection, position, now)
	if err != nil {
		return fmt.Errorf("projection: save checkpoint: %w", err)
	}
	return nil
}

// Reset sets a projection checkpoint back to zero for replay/rebuild.
func (s *MySQLCheckpoints) Reset(ctx context.Context, projection string) error {
	return s.Rewind(ctx, projection, 0)
}

// Rewind moves a projection checkpoint backward and clears its lease.
func (s *MySQLCheckpoints) Rewind(ctx context.Context, projection string, position int64) error {
	return s.rewind(ctx, nil, projection, position)
}

// RewindTx moves a checkpoint inside the rebuild transaction.
func (s *MySQLCheckpoints) RewindTx(ctx context.Context, tx core.Db, projection string, position int64) error {
	return s.rewind(ctx, tx, projection, position)
}

func (s *MySQLCheckpoints) rewind(ctx context.Context, tx core.Db, projection string, position int64) error {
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
	_, err = exec.ExecContext(ctx, "INSERT INTO `"+s.table+"` (`projection`, `position`, `lease_owner`, `lease_until`, `updated_at`) VALUES (?, ?, '', NULL, ?) ON DUPLICATE KEY UPDATE `position` = VALUES(`position`), `lease_owner` = '', `lease_until` = NULL, `updated_at` = VALUES(`updated_at`)", projection, position, time.Now().UTC())
	if err != nil {
		return fmt.Errorf("projection: rewind checkpoint: %w", err)
	}
	return nil
}

// Claim obtains or renews a lease if no other live owner holds it.
func (s *MySQLCheckpoints) Claim(ctx context.Context, projection, owner string, ttl time.Duration) (bool, error) {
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
	if _, err := exec.ExecContext(ctx, "INSERT INTO `"+s.table+"` (`projection`, `position`, `lease_owner`, `lease_until`, `updated_at`) VALUES (?, 0, '', NULL, ?) ON DUPLICATE KEY UPDATE `projection` = VALUES(`projection`)", projection, now); err != nil {
		return false, fmt.Errorf("projection: ensure checkpoint row: %w", err)
	}
	result, err := exec.ExecContext(ctx, "UPDATE `"+s.table+"` SET `lease_owner` = ?, `lease_until` = ?, `updated_at` = ? WHERE `projection` = ? AND (`lease_owner` = '' OR `lease_owner` = ? OR `lease_until` IS NULL OR `lease_until` < ?)", owner, until, now, projection, owner, now)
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
func (s *MySQLCheckpoints) Release(ctx context.Context, projection, owner string) error {
	if ctx == nil {
		ctx = context.Background()
	}
	exec, err := s.executor(nil)
	if err != nil {
		return err
	}
	_, err = exec.ExecContext(ctx, "UPDATE `"+s.table+"` SET `lease_owner` = '', `lease_until` = NULL, `updated_at` = ? WHERE `projection` = ? AND `lease_owner` = ?", time.Now().UTC(), projection, owner)
	if err != nil {
		return fmt.Errorf("projection: release lease: %w", err)
	}
	return nil
}
