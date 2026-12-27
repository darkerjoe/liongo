// +----------------------------------------------------------------------
// | darkerjoe [ TheNightGaveMeBlackEyes,ButIUseThemToSearchForLight ]
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Author: darkerjoe <xujoehall@gmail.com> | <gzxuchao@163.com>
// +----------------------------------------------------------------------
// | Description: sqlx tests
// +----------------------------------------------------------------------
package sqlx

import (
	"context"
	"database/sql"
	"testing"

	"github.com/darkerjoe/liongo/core"
)

type executorDB struct {
	core.Db
}

func (executorDB) ExecContext(context.Context, string, ...any) (sql.Result, error) {
	return nil, nil
}

func (executorDB) QueryContext(context.Context, string, ...any) (*sql.Rows, error) {
	return nil, nil
}

func (executorDB) QueryRowContext(context.Context, string, ...any) *sql.Row {
	return nil
}

func TestExecutorFor(t *testing.T) {
	if _, ok := ExecutorFor(nil); ok {
		t.Fatal("nil db should not produce an executor")
	}
	exec, ok := ExecutorFor(executorDB{})
	if !ok || exec == nil {
		t.Fatalf("ExecutorFor = %v, %v", exec, ok)
	}
	if _, ok := ExecutorFor(struct{ core.Db }{}); ok {
		t.Fatal("db without SQL executor should not match")
	}
}
