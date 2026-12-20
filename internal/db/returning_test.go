// +----------------------------------------------------------------------
// | darkerjoe [ TheNightGaveMeBlackEyes,ButIUseThemToSearchForLight ]
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Author: darkerjoe <xujoehall@gmail.com> | <gzxuchao@163.com>
// +----------------------------------------------------------------------
// | Description: 单元测试：returning_test.go
// +----------------------------------------------------------------------

package db

import (
	"testing"

	"github.com/darkerjoe/liongo/v8/dbkit"
	dbinternal "github.com/darkerjoe/liongo/v8/internal/db/internal"
)

func TestReturningColumn(t *testing.T) {
	table := dbinternal.TableInfo{
		Pid: "id",
		Columns: []dbinternal.TableColumns{
			{Name: "id", Type: "bigint", IsPk: true},
		},
	}
	cases := []struct {
		dialect dbkit.Dialect
		want    string
	}{
		{dbkit.MySQLDialect{}, ""},
		{dbkit.PostgresDialect{}, "id"},
		{dbkit.SQLiteDialect{}, "id"},
		{dbkit.SQLServerDialect{}, "id"},
	}
	for _, test := range cases {
		m := &SQL{dialect: test.dialect, TableInfo: table}
		if got := m.returningColumn(); got != test.want {
			t.Errorf("%s returningColumn = %q, want %q", test.dialect.Name(), got, test.want)
		}
	}
}

func TestInsertResult(t *testing.T) {
	result := insertResult{id: 7, rows: 1}
	if id, err := result.LastInsertId(); err != nil || id != 7 {
		t.Fatalf("id=%d err=%v", id, err)
	}
	if rows, err := result.RowsAffected(); err != nil || rows != 1 {
		t.Fatalf("rows=%d err=%v", rows, err)
	}
}
