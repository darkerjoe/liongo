// +----------------------------------------------------------------------
// | darkerjoe [ TheNightGaveMeBlackEyes,ButIUseThemToSearchForLight ]
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Author: darkerjoe <xujoehall@gmail.com> | <gzxuchao@163.com>
// +----------------------------------------------------------------------
// | Description: 构建器 Limit/Offset/Count/幂等(第 7 轮)单元测试
// +----------------------------------------------------------------------

package builder

import (
	"strings"
	"testing"

	"github.com/darkerjoe/liongo/core"
)

func TestWhereIdempotent(t *testing.T) {
	b := NewMysqlBuilder(mockTableInfo)
	b.Where(map[string]any{"id": 1})
	b.Where(map[string]any{"id": 2})
	b.Select()

	sql := strings.Join(b.GetPreStmt(), " ")
	if got := strings.Count(sql, "id = ?"); got != 1 {
		t.Errorf("id 条件出现 %d 次, want 1; sql=%s", got, sql)
	}
}

func TestLimitOffsetSQL(t *testing.T) {
	b := NewMysqlBuilder(mockTableInfo)
	b.Where(map[string]any{"status": "todo"}).Limit(10).Offset(20).Select()

	sql := strings.Join(b.GetPreStmt(), " ")
	if !strings.Contains(sql, "LIMIT ? OFFSET ?") {
		t.Errorf("SQL 缺少 LIMIT/OFFSET: %s", sql)
	}
	args := b.GetPreArgs()
	if len(args) != 3 {
		t.Errorf("args = %v, want 3 个", args)
	}
}

func TestCountSQL(t *testing.T) {
	b := NewMysqlBuilder(mockTableInfo)
	b.Where(map[string]any{"status": "todo"}).Count()

	sql := strings.Join(b.GetPreStmt(), " ")
	if !strings.Contains(sql, "SELECT COUNT(*) FROM task") {
		t.Errorf("Count SQL 异常: %s", sql)
	}
	if !strings.Contains(sql, "WHERE status = ?") {
		t.Errorf("Count SQL 未复用 Where: %s", sql)
	}
}

func TestInsertStatemNoTrailingComma(t *testing.T) {
	b := NewMysqlBuilder(mockTableInfo)
	b.Insert(map[string]any{"uid": "x", "title": "t"})

	statem := strings.Join(b.GetStrStmt(), " ")
	if strings.Contains(statem, ", )") {
		t.Errorf("字面量 SQL 仍有尾逗号: %s", statem)
	}
}

var _ core.DbBuilder = (*MysqlBuilder)(nil)
