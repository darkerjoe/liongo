// +----------------------------------------------------------------------
// | darkerjoe [ TheNightGaveMeBlackEyes,ButIUseThemToSearchForLight ]
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Author: darkerjoe <xujoehall@gmail.com> | <gzxuchao@163.com>
// +----------------------------------------------------------------------
// | Description: SQL-backed command idempotency store
// +----------------------------------------------------------------------
package idempotency

import (
	"context"
	"database/sql"
	"fmt"
	"regexp"
	"strings"
	"time"

	"github.com/darkerjoe/liongo/core"
	"github.com/darkerjoe/liongo/dbkit"
	"github.com/darkerjoe/liongo/internal/x/sqlx"
)

const defaultTable = "ddd_command_idempotency"

var identifierPattern = regexp.MustCompile(`^[A-Za-z0-9_]+$`)

// Store persists command idempotency claims by key and expiry.
type Store struct {
	db      core.Db
	table   string
	dialect dbkit.Dialect
}

// New creates a SQL idempotency store. The table must already exist; see
// ops/migrations/idempotency. Dialects: mysql, postgres, sqlite, sqlserver.
func New(db core.Db, table string) (*Store, error) {
	if db == nil || db.DB() == nil {
		return nil, fmt.Errorf("idempotency: db is nil")
	}
	if table == "" {
		table = defaultTable
	}
	if !identifierPattern.MatchString(table) {
		return nil, fmt.Errorf("idempotency: invalid table %q", table)
	}
	name := ""
	if namer, ok := db.(interface{ DialectName() string }); ok {
		name = namer.DialectName()
	}
	var dialect dbkit.Dialect
	switch name {
	case "mysql":
		dialect = dbkit.MySQLDialect{}
	case "postgres":
		dialect = dbkit.PostgresDialect{}
	case "sqlite":
		dialect = dbkit.SQLiteDialect{}
	case "sqlserver":
		dialect = dbkit.SQLServerDialect{}
	default:
		return nil, fmt.Errorf("idempotency: unsupported dialect %q", name)
	}
	return &Store{db: db, table: table, dialect: dialect}, nil
}

func (s *Store) executor() (sqlx.Executor, error) {
	exec, ok := sqlx.ExecutorFor(s.db)
	if !ok {
		return nil, fmt.Errorf("idempotency: db driver does not support SQL")
	}
	return exec, nil
}

func (s *Store) query(sqlText string) (string, error) {
	return dbkit.Rebind(sqlText, s.dialect)
}

func (s *Store) tableSQL() string {
	switch s.dialect.Name() {
	case "mysql":
		return "`" + s.table + "`"
	case "sqlserver":
		return "[" + s.table + "]"
	default:
		return `"` + s.table + `"`
	}
}

func (s *Store) keySQL() string {
	switch s.dialect.Name() {
	case "mysql":
		return "`idempotency_key`"
	case "sqlserver":
		return "[idempotency_key]"
	default:
		return `"idempotency_key"`
	}
}

// Acquire claims a key until ttl expires.
func (s *Store) Acquire(ctx context.Context, key string, ttl time.Duration) (bool, error) {
	if ctx == nil {
		ctx = context.Background()
	}
	if key == "" || ttl <= 0 {
		return false, fmt.Errorf("idempotency: invalid key or ttl")
	}
	exec, err := s.executor()
	if err != nil {
		return false, err
	}
	now := time.Now().Unix()
	expiresAt := now + int64(ttl/time.Second)
	if ttl < time.Second {
		expiresAt = now + 1
	}
	selectSQL, err := s.query("SELECT expires_at FROM " + s.tableSQL() + " WHERE " + s.keySQL() + " = ?")
	if err != nil {
		return false, err
	}
	var current int64
	err = exec.QueryRowContext(ctx, selectSQL, key).Scan(&current)
	if err != nil && err != sql.ErrNoRows {
		return false, fmt.Errorf("idempotency: read claim: %w", err)
	}
	if err == nil {
		if current > now {
			return false, nil
		}
		deleteSQL, err := s.query("DELETE FROM " + s.tableSQL() + " WHERE " + s.keySQL() + " = ? AND expires_at <= ?")
		if err != nil {
			return false, err
		}
		result, err := exec.ExecContext(ctx, deleteSQL, key, now)
		if err != nil {
			return false, fmt.Errorf("idempotency: expire claim: %w", err)
		}
		if affected, _ := result.RowsAffected(); affected == 0 {
			return false, nil
		}
	}
	insertSQL, err := s.query("INSERT INTO " + s.tableSQL() + " (idempotency_key, expires_at, created_at) VALUES (?, ?, ?)")
	if err != nil {
		return false, err
	}
	if _, err := exec.ExecContext(ctx, insertSQL, key, expiresAt, now); err != nil {
		if isDuplicate(err) {
			return false, nil
		}
		return false, fmt.Errorf("idempotency: insert claim: %w", err)
	}
	return true, nil
}

// Complete keeps the key held until its expiry.
func (s *Store) Complete(ctx context.Context, key string) error {
	if ctx != nil && ctx.Err() != nil {
		return ctx.Err()
	}
	return nil
}

// Release removes a claim after a failed command.
func (s *Store) Release(ctx context.Context, key string) error {
	if ctx == nil {
		ctx = context.Background()
	}
	exec, err := s.executor()
	if err != nil {
		return err
	}
	query, err := s.query("DELETE FROM " + s.tableSQL() + " WHERE " + s.keySQL() + " = ?")
	if err != nil {
		return err
	}
	if _, err := exec.ExecContext(ctx, query, key); err != nil {
		return fmt.Errorf("idempotency: release claim: %w", err)
	}
	return nil
}

func isDuplicate(err error) bool {
	message := strings.ToLower(err.Error())
	return strings.Contains(message, "duplicate") || strings.Contains(message, "unique constraint") || strings.Contains(message, "unique key")
}
