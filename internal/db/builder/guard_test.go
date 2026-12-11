// +----------------------------------------------------------------------
// | darkerjoe [ TheNightGaveMeBlackEyes,ButIUseThemToSearchForLight ]
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Author: darkerjoe <xujoehall@gmail.com> | <gzxuchao@163.com>
// +----------------------------------------------------------------------
// | Description: 构建器护栏测试(无条件更新/条件列白名单)
// +----------------------------------------------------------------------

package builder

import (
	"strings"
	"testing"

	"github.com/darkerjoe/liongo/core"
	"github.com/darkerjoe/liongo/internal/db/condition"
)

func TestUpdateRequiresWhere(t *testing.T) {
	b := NewMysqlBuilder(mockTableInfo)
	b.Update(map[string]any{"title": "x"})
	if len(b.GetErr()) == 0 {
		t.Fatal("无 WHERE 的 UPDATE 应报错")
	}
}

func TestUpdateWithWhere(t *testing.T) {
	b := NewMysqlBuilder(mockTableInfo)
	b.Where(map[string]any{"id": 1}).Update(map[string]any{"title": "x"})
	if errs := b.GetErr(); len(errs) != 0 {
		t.Fatalf("不应报错: %v", errs)
	}
	sql := strings.Join(b.GetPreStmt(), " ")
	if !strings.Contains(sql, "UPDATE task") || !strings.Contains(sql, "WHERE id = ?") {
		t.Fatalf("SQL 异常: %s", sql)
	}
}

func TestUpdateWithPrimaryKeyData(t *testing.T) {
	b := NewMysqlBuilder(mockTableInfo)
	// data 中带主键时 Data() 会自动补 WHERE
	b.Update(map[string]any{"id": 2, "title": "x"})
	if errs := b.GetErr(); len(errs) != 0 {
		t.Fatalf("主键条件应视为有效 WHERE: %v", errs)
	}
}

func TestConditionColumnWhitelist(t *testing.T) {
	cond := condition.NewExpire[string]("status")
	cond.Expir = "eq"
	cond.Value = []string{"todo"}

	b := NewMysqlBuilder(mockTableInfo)
	b.ConditionWhere([]core.DbCondition{cond})
	if errs := b.GetErr(); len(errs) != 0 {
		t.Fatalf("合法列不应报错: %v", errs)
	}

	bad := condition.NewExpire[string]("evil_column")
	bad.Expir = "eq"
	bad.Value = []string{"x"}
	b2 := NewMysqlBuilder(mockTableInfo)
	b2.ConditionWhere([]core.DbCondition{bad})
	if len(b2.GetErr()) == 0 {
		t.Fatal("非法条件列应报错")
	}
}
