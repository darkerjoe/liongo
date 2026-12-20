// +----------------------------------------------------------------------
// | darkerjoe [ TheNightGaveMeBlackEyes,ButIUseThemToSearchForLight ]
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Author: darkerjoe <xujoehall@gmail.com> | <gzxuchao@163.com>
// +----------------------------------------------------------------------
// | Description: 跨方言 Condition/Builder 生成测试
// +----------------------------------------------------------------------
package builder

import (
	"strings"
	"testing"
	"time"

	"github.com/darkerjoe/liongo/v8/core"
	"github.com/darkerjoe/liongo/v8/dbkit"
	"github.com/darkerjoe/liongo/v8/internal/db/condition"
	"github.com/darkerjoe/liongo/v8/internal/db/internal"
)

func dialectTable() internal.TableInfo {
	return internal.TableInfo{
		Name: "tasks",
		Pid:  "id",
		Columns: []internal.TableColumns{
			{Name: "id", Type: "bigint", IsPk: true},
			{Name: "title", Type: "varchar"},
			{Name: "status", Type: "varchar"},
			{Name: "created_at", Type: "datetime"},
		},
	}
}

func TestConditionBuilderAcrossDialects(t *testing.T) {
	dialects := []dbkit.Dialect{
		dbkit.MySQLDialect{},
		dbkit.PostgresDialect{},
		dbkit.SQLiteDialect{},
		dbkit.SQLServerDialect{},
	}
	for _, dialect := range dialects {
		t.Run(dialect.Name(), func(t *testing.T) {
			b := NewBuilder(dialectTable(), dialect)
			b.Field("id,title,status,created_at")
			b.Order(map[string]string{"id": "ASC"}, true)

			like := condition.NewExpire[string]("title")
			like.Expir = "like"
			like.Value = []string{"hello"}

			in := condition.NewExpire[string]("status")
			in.Expir = "in"
			in.Value = []string{"open", "done"}

			rangeCond := condition.NewRange[int64]("id")
			min, max := int64(10), int64(20)
			rangeCond.Min = &min
			rangeCond.Max = &max

			timeCond := condition.NewExpireTime("created_at")
			timeCond.Expir = "gte"
			timeCond.Value = []time.Time{time.Now().Add(-time.Hour)}

			b.ConditionWhere([]core.DbCondition{like, in, rangeCond, timeCond})
			b.Find()
			if errs := b.GetErr(); len(errs) > 0 {
				t.Fatalf("builder errors: %v", errs)
			}
			sql := strings.Join(strings.Fields(strings.Join(b.GetPreStmt(), " ")), " ")
			for _, want := range []string{"LIKE ?", "IN ( ?, ? )", "id >= ? AND id < ?", "created_at >= ?"} {
				if !strings.Contains(sql, want) {
					t.Fatalf("sql missing %q: %s", want, sql)
				}
			}
			if len(b.GetPreArgs()) < 6 {
				t.Fatalf("args=%v", b.GetPreArgs())
			}
			rebound, err := dbkit.Rebind(sql, dialect)
			if err != nil {
				t.Fatal(err)
			}
			if dialect.Name() == "postgres" && !strings.Contains(rebound, "$1") {
				t.Fatalf("postgres placeholders not rebound: %s", rebound)
			}
			if dialect.Name() == "sqlserver" && !strings.Contains(rebound, "@p1") {
				t.Fatalf("sqlserver placeholders not rebound: %s", rebound)
			}
		})
	}
}
