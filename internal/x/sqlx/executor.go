// +----------------------------------------------------------------------
// | darkerjoe [ TheNightGaveMeBlackEyes,ButIUseThemToSearchForLight ]
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Author: darkerjoe <xujoehall@gmail.com> | <gzxuchao@163.com>
// +----------------------------------------------------------------------
// | Description: Shared transaction-aware SQL executor adapter
// +----------------------------------------------------------------------
package sqlx

import (
	"context"
	"database/sql"

	"github.com/darkerjoe/liongo/core"
)

// Executor is implemented by the framework SQL drivers. It intentionally
// exposes only raw execution so storage packages can use their own SQL.
type Executor interface {
	ExecContext(ctx context.Context, query string, args ...any) (sql.Result, error)
	QueryContext(ctx context.Context, query string, args ...any) (*sql.Rows, error)
	QueryRowContext(ctx context.Context, query string, args ...any) *sql.Row
}

// ExecutorFor returns the raw SQL executor for a framework DB object.
func ExecutorFor(db core.Db) (Executor, bool) {
	if db == nil {
		return nil, false
	}
	exec, ok := db.(Executor)
	return exec, ok
}
