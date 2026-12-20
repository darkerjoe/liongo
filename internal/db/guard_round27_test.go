// +----------------------------------------------------------------------
// | darkerjoe [ TheNightGaveMeBlackEyes,ButIUseThemToSearchForLight ]
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Author: darkerjoe <xujoehall@gmail.com> | <gzxuchao@163.com>
// +----------------------------------------------------------------------
// | Description: Save/Transaction 护栏集成测试(第 27 轮)
// +----------------------------------------------------------------------

package db

import (
	"fmt"
	"testing"
	"time"

	"github.com/darkerjoe/liongo/v8/core"
)

func TestSaveZeroPidInserts(t *testing.T) {
	ins := newTestDb(t)
	defer ins.Close()

	before, err := ins.Table("task").Count()
	if err != nil {
		t.Fatal(err)
	}
	uid := fmt.Sprintf("zero-pid-%d", time.Now().UnixNano())
	res, err := ins.Table("task").Save(map[string]any{
		"id":       0,
		"uid":      uid,
		"title":    "zero pid",
		"descript": "zero pid",
		"status":   "todo",
		"priority": "low",
		"category": "test",
		"due_date": 0,
	})
	if err != nil {
		t.Fatalf("零值主键应走 Insert: %v", err)
	}
	id, err := res.LastInsertId()
	if err != nil || id == 0 {
		t.Fatalf("应生成自增主键: id=%d err=%v", id, err)
	}
	after, err := ins.Table("task").Count()
	if err != nil {
		t.Fatal(err)
	}
	if after != before+1 {
		t.Fatalf("count=%d, want %d", after, before+1)
	}
	if _, err := ins.Table("task").Where(map[string]any{"uid": uid}).Delete(nil); err != nil {
		t.Fatal(err)
	}
}

func TestTransactionPanicRollback(t *testing.T) {
	ins := newTestDb(t)
	defer ins.Close()
	if _, err := ins.Table("task").Count(); err != nil {
		t.Fatal(err)
	}
	before, _ := ins.Table("task").Count()

	func() {
		defer func() {
			if rec := recover(); rec == nil {
				t.Error("应向上抛出 panic")
			}
		}()
		_ = ins.Transaction(func(tx core.Db) error {
			if _, err := tx.Table("task").Insert(map[string]any{
				"uid":      fmt.Sprintf("panic-%d", time.Now().UnixNano()),
				"title":    "panic",
				"descript": "panic",
				"status":   "todo",
				"priority": "low",
				"category": "test",
				"due_date": 0,
			}); err != nil {
				return err
			}
			panic("boom")
		})
	}()

	after, err := ins.Table("task").Count()
	if err != nil {
		t.Fatal(err)
	}
	if after != before {
		t.Fatalf("panic 后应回滚: before=%d after=%d", before, after)
	}
}

func TestTransactionBuilderReady(t *testing.T) {
	ins := newTestDb(t)
	defer ins.Close()
	if _, err := ins.Table("task").Field("id").Find(); err != nil {
		t.Fatal(err)
	}

	err := ins.Transaction(func(tx core.Db) error {
		// 不重新 Table() 也应能用链式方法(构建器已初始化)
		_, err := tx.Where(map[string]any{"id": 1}).Field("id").Find()
		return err
	})
	if err != nil {
		t.Fatalf("事务内链式调用失败: %v", err)
	}
}
