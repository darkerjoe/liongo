// +----------------------------------------------------------------------
// | darkerjoe [ TheNightGaveMeBlackEyes,ButIUseThemToSearchForLight ]
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Author: darkerjoe <xujoehall@gmail.com> | <gzxuchao@163.com>
// +----------------------------------------------------------------------
// | Description: 事务/分页/缓存(第 7 轮)单元测试
// +----------------------------------------------------------------------

package db

import (
	"errors"
	"fmt"
	"testing"
	"time"

	"github.com/darkerjoe/liongo/v8/core"
)

func newTestDb(t *testing.T) core.Db {
	t.Helper()
	ins, err := NewMysqlWithConf(&MysqlConfig)
	if err != nil {
		t.Fatalf("NewMysqlWithConf error: %v", err)
	}
	return ins
}

func TestTransactionRollback(t *testing.T) {
	ins := newTestDb(t)
	defer ins.Close()

	before, err := ins.Table("task").Count()
	if err != nil {
		t.Fatalf("Count error: %v", err)
	}

	err = ins.Transaction(func(tx core.Db) error {
		if _, err := tx.Table("task").Insert(map[string]any{
			"uid":      fmt.Sprintf("tx-rb-%d", time.Now().UnixNano()),
			"title":    "tx rollback",
			"descript": "tx rollback",
			"status":   "todo",
			"priority": "low",
			"category": "test",
			"due_date": 0,
		}); err != nil {
			return err
		}
		return errors.New("boom")
	})
	if err == nil {
		t.Fatal("事务回调返回错误时应回滚并返回错误")
	}

	after, err := ins.Table("task").Count()
	if err != nil {
		t.Fatalf("Count error: %v", err)
	}
	if after != before {
		t.Errorf("回滚后 count = %d, want %d", after, before)
	}
}

func TestTransactionCommit(t *testing.T) {
	ins := newTestDb(t)
	defer ins.Close()

	uid := fmt.Sprintf("tx-ok-%d", time.Now().UnixNano())
	before, err := ins.Table("task").Count()
	if err != nil {
		t.Fatal(err)
	}

	err = ins.Transaction(func(tx core.Db) error {
		_, err := tx.Table("task").Insert(map[string]any{
			"uid":      uid,
			"title":    "tx commit",
			"descript": "tx commit",
			"status":   "todo",
			"priority": "low",
			"category": "test",
			"due_date": 0,
		})
		return err
	})
	if err != nil {
		t.Fatalf("Transaction error: %v", err)
	}

	after, err := ins.Table("task").Count()
	if err != nil {
		t.Fatal(err)
	}
	if after != before+1 {
		t.Fatalf("提交后 count = %d, want %d", after, before+1)
	}

	// 清理测试数据
	if _, err := ins.Table("task").Where(map[string]any{"uid": uid}).Delete(nil); err != nil {
		t.Fatalf("清理失败: %v", err)
	}
}

func TestTransactionNestedRejected(t *testing.T) {
	ins := newTestDb(t)
	defer ins.Close()

	err := ins.Transaction(func(tx core.Db) error {
		return tx.Transaction(func(core.Db) error { return nil })
	})
	if err == nil {
		t.Fatal("嵌套事务应返回错误")
	}
}

func TestLimitOffsetCount(t *testing.T) {
	ins := newTestDb(t)
	defer ins.Close()

	total, err := ins.Table("task").Count()
	if err != nil {
		t.Fatalf("Count error: %v", err)
	}
	if total < 0 {
		t.Fatalf("Count = %d", total)
	}

	rows, err := ins.Table("task").
		Field("id").
		Order(map[string]string{"id": "ASC"}, false).
		Limit(2).
		Offset(0).
		Select()
	if err != nil {
		t.Fatalf("Select(Limit/Offset) error: %v", err)
	}
	defer rows.Close()

	n := 0
	for rows.Next() {
		n++
	}
	if err := rows.Err(); err != nil {
		t.Fatal(err)
	}
	if total >= 2 && n != 2 {
		t.Errorf("返回 %d 行, want 2", n)
	}
}

func TestResetClearsWhere(t *testing.T) {
	ins := newTestDb(t)
	defer ins.Close()

	ins.Table("task").Where(map[string]any{"id": 1}).Reset()
	// Reset 后不应带旧的 Where; 这里只验证能正常构建与执行
	if _, err := ins.Field("id").Find(); err != nil {
		t.Fatalf("Reset 后 Find error: %v", err)
	}
}

func TestTableMetaCache(t *testing.T) {
	ins := newTestDb(t)
	defer ins.Close()

	SetTableCacheTTL(0) // 强制每次都查, 验证刷新路径
	if _, err := ins.Table("task").Field("id").Find(); err != nil {
		t.Fatalf("Table() error: %v", err)
	}
	RefreshTable("", "")
	if _, err := ins.Table("task").Field("id").Find(); err != nil {
		t.Fatalf("RefreshTable 后 Table() error: %v", err)
	}
}
