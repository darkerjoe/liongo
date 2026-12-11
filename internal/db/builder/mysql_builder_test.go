// +----------------------------------------------------------------------
// | darkerjoe [ TheNightGaveMeBlackEyes,ButIUseThemToSearchForLight ]
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Author: darkerjoe <xujoehall@gmail.com> | <gzxuchao@163.com>
// +----------------------------------------------------------------------
// | Description: MysqlBuilder Mysql驱动构建器测试文件
// +----------------------------------------------------------------------

package builder

import (
	"strings"
	"testing"
	"time"

	"github.com/darkerjoe/liongo/core"
	"github.com/darkerjoe/liongo/dbkit"
	"github.com/darkerjoe/liongo/internal/db/condition"
	"github.com/darkerjoe/liongo/internal/db/internal"
)

// 模拟 TableInfo
var mockTableInfo = internal.TableInfo{
	Name: "task",
	Pid:  "id",
	Uid:  "uid",
	Columns: []internal.TableColumns{
		{Name: "id", Type: "bigint", Leng: 20, IsPk: true, IsId: false},
		{Name: "uid", Type: "char", Leng: 32, IsPk: false, IsId: true},
		{Name: "title", Type: "varchar", Leng: 55, IsPk: false, IsId: false},
		{Name: "descript", Type: "varchar", Leng: 255, IsPk: false, IsId: false},
		{Name: "status", Type: "varchar", Leng: 55, IsPk: false, IsId: true},
		{Name: "priority", Type: "varchar", Leng: 55, IsPk: false, IsId: true},
		{Name: "category", Type: "varchar", Leng: 55, IsPk: false, IsId: false},
		{Name: "due_date", Type: "int", Leng: 0, IsPk: false, IsId: false},
		{Name: "created_at", Type: "datetime", Leng: 0, IsPk: false, IsId: false},
		{Name: "updated_at", Type: "datetime", Leng: 0, IsPk: false, IsId: false},
	},
}

func TestFind(t *testing.T) {
	builder := NewMysqlBuilder(mockTableInfo)
	builder.Field("id,uid,title").Order(map[string]string{"id": "asc", "title": "DESC", "due_date": "desc", "spy": "desc"}, true)
	builder.Where(map[string]any{"id": 1, "title": "testTitle"})

	categoryExpireWhere := condition.NewExpire[string]("category")
	categoryExpireWhere.Expir = "in"
	categoryExpireWhere.Value = []string{"word", "study"}

	dueDateRangWhere := condition.NewRange[int64]("due_date")
	minVal := int64(12)
	maxVal := int64(1200)
	dueDateRangWhere.Min = &minVal
	dueDateRangWhere.Max = &maxVal

	createAtRT := condition.NewRangeTime("created_at")
	min, _ := time.Parse("2006-05-04 15:02:01", "2026-06-30 20:24:30")
	max, _ := time.Parse("2006-05-04 15:02:01", "2026-07-03 20:24:30")
	createAtRT.Min = &min
	createAtRT.Max = &max

	builder.ConditionWhere([]core.DbCondition{
		categoryExpireWhere,
		dueDateRangWhere,
		createAtRT,
	})
	builder.Find()
	// 构建测试表格
	var tests = []struct {
		name     string
		argsGot  int
		argsWant int
		got      string
		want     string
	}{
		{
			"get Find()",
			len(builder.GetPreArgs()),
			8,
			strings.Join(builder.GetPreStmt(), " "),
			"SELECT id,uid,title FROM task WHERE id = ? AND title = ? AND category IN (  ?, ? ) AND due_date >= ? AND due_date < ? AND created_at >= ? AND created_at < ? ORDER BY id ASC, due_date DESC LIMIT 1",
		},
	}
	// args := fmt.Sprintf("id: %v title: %v ca_min: %v ca.max: %v", builder.GetPreArgs()...)
	// fmt.Println(args)
	for _, item := range tests {
		if item.got != item.want {
			t.Errorf("%s :prepare is not equal, want(%s), got(%s)", item.name, item.want, item.got)
		}
		if item.argsGot != item.argsWant {
			t.Errorf("%s :args length is not equal, argsWant(%d), argsGot(%d)", item.name, item.argsWant, item.argsGot)
		}
	}
}
func TestSelect(t *testing.T) {
	builder := NewMysqlBuilder(mockTableInfo)

	titleLikeCondition := condition.NewExpire[string]("title")
	titleLikeCondition.Expir = "like"
	titleLikeCondition.Value = []string{"test select title"}

	statusLefLikeCondition := condition.NewExpire[string]("status")
	statusLefLikeCondition.Expir = "left_like"
	statusLefLikeCondition.Value = []string{"done"}

	builder.ConditionWhere([]core.DbCondition{titleLikeCondition, statusLefLikeCondition})

	builder.Select()

	// 构建测试表格
	var tests = []struct {
		name     string
		argsGot  int
		argsWant int
		got      string
		want     string
	}{
		{
			"get Select()",
			len(builder.GetPreArgs()),
			2,
			strings.Join(builder.GetPreStmt(), " "),
			"SELECT id,uid,title,descript,status,priority,category,due_date,created_at,updated_at FROM task WHERE title LIKE ? AND status LIKE ?",
		},
	}
	for _, item := range tests {
		if item.got != item.want {
			t.Errorf("%s :prepare is not equal, want(%s), got(%s)", item.name, item.want, item.got)
		}
		if item.argsGot != item.argsWant {
			t.Errorf("%s :args length is not equal, argsWant(%d), argsGot(%d)", item.name, item.argsWant, item.argsGot)
		}
	}
}
func TestInsert(t *testing.T) {
	builder := NewMysqlBuilder(mockTableInfo)

	titleLikeCondition := condition.NewExpire[string]("title")
	titleLikeCondition.Expir = "like"
	titleLikeCondition.Value = []string{"test select title"}

	statusLefLikeCondition := condition.NewExpire[string]("status")
	statusLefLikeCondition.Expir = "left_like"
	statusLefLikeCondition.Value = []string{"done"}

	builder.ConditionWhere([]core.DbCondition{titleLikeCondition, statusLefLikeCondition})

	builder.Insert(map[string]any{"title": "test", "status": "done"})

	// 构建测试表格
	var tests = []struct {
		name     string
		argsGot  int
		argsWant int
		got      string
		want     string
	}{
		{
			"get Insert()",
			len(builder.GetPreArgs()),
			2,
			strings.Join(builder.GetPreStmt(), " "),
			"INSERT INTO task ( title, status ) VALUES ( ?, ? )",
		},
	}
	for _, item := range tests {
		if item.got != item.want {
			t.Errorf("%s :prepare is not equal, want(%s), got(%s)", item.name, item.want, item.got)
		}
		if item.argsGot != item.argsWant {
			t.Errorf("%s :args length is not equal, argsWant(%d), argsGot(%d)", item.name, item.argsWant, item.argsGot)
		}
	}
}
func TestInserts(t *testing.T) {
	builder := NewMysqlBuilder(mockTableInfo)

	titleLikeCondition := condition.NewExpire[string]("title")
	titleLikeCondition.Expir = "like"
	titleLikeCondition.Value = []string{"test select title"}

	statusLefLikeCondition := condition.NewExpire[string]("status")
	statusLefLikeCondition.Expir = "left_like"
	statusLefLikeCondition.Value = []string{"done"}

	builder.ConditionWhere([]core.DbCondition{titleLikeCondition, statusLefLikeCondition})

	builder.Inserts([]map[string]any{
		{"id": 1, "title": "demo1", "status": "done1"},
		{"id": 2, "title": "demo2", "status": "done2"},
		{"id": 3, "title": "demo3", "status": "done3"},
	})

	// 构建测试表格
	var tests = []struct {
		name     string
		argsGot  int
		argsWant int
		got      string
		want     string
	}{
		{
			"get Inserts()",
			len(builder.GetPreArgs()),
			9,
			strings.Join(builder.GetPreStmt(), " "),
			"INSERT INTO task ( id, title, status ) VALUES ( ?, ?, ? ), ( ?, ?, ? ), ( ?, ?, ? )",
		},
	}
	for _, item := range tests {
		if item.got != item.want {
			t.Errorf("%s :prepare is not equal, want(%s), got(%s)", item.name, item.want, item.got)
		}
		if item.argsGot != item.argsWant {
			t.Errorf("%s :args length is not equal, argsWant(%d), argsGot(%d)", item.name, item.argsWant, item.argsGot)
		}
	}
}
func TestUpdate(t *testing.T) {
	builder := NewMysqlBuilder(mockTableInfo)
	builder.Field("id,uid,title")
	builder.Where(map[string]any{"id": 1, "title": "testTitle"})

	categoryExpireWhere := condition.NewExpire[string]("category")
	categoryExpireWhere.Expir = "in"
	categoryExpireWhere.Value = []string{"word", "study"}

	dueDateRangWhere := condition.NewRange[int64]("due_date")
	minVal := int64(12)
	maxVal := int64(1200)
	dueDateRangWhere.Min = &minVal
	dueDateRangWhere.Max = &maxVal

	createAtRT := condition.NewRangeTime("created_at")
	min, _ := time.Parse("2006-05-04 15:02:01", "2026-06-30 20:24:30")
	max, _ := time.Parse("2006-05-04 15:02:01", "2026-07-03 20:24:30")
	createAtRT.Min = &min
	createAtRT.Max = &max

	builder.ConditionWhere([]core.DbCondition{
		categoryExpireWhere,
		dueDateRangWhere,
		createAtRT,
	})
	data := map[string]any{
		"descript": "demo descript",
		"priority": "low",
		"status":   "done",
		"due_date": 12,
	}

	builder.Data(data)
	builder.Update(data)
	// 构建测试表格
	var tests = []struct {
		name     string
		argsGot  int
		argsWant int
		got      string
		want     string
	}{
		{
			"get Update()",
			len(builder.GetPreArgs()),
			12,
			strings.Join(builder.GetPreStmt(), " "),
			"UPDATE task SET descript = ?, status = ?, priority = ?, due_date = ? WHERE id = ? AND title = ? AND category IN (  ?, ? ) AND due_date >= ? AND due_date < ? AND created_at >= ? AND created_at < ?",
		},
	}
	for _, item := range tests {
		if item.got != item.want {
			t.Errorf("%s :prepare is not equal, want(%s), got(%s)", item.name, item.want, item.got)
		}
		if item.argsGot != item.argsWant {
			t.Errorf("%s :args length is not equal, argsWant(%d), argsGot(%d)", item.name, item.argsWant, item.argsGot)
		}
	}
}
func TestDelete(t *testing.T) {
	builder := NewMysqlBuilder(mockTableInfo)
	builder.Field("id,uid,title")
	builder.Where(map[string]any{"id": 1, "title": "testTitle"})

	categoryExpireWhere := condition.NewExpire[string]("category")
	categoryExpireWhere.Expir = "in"
	categoryExpireWhere.Value = []string{"word", "study"}

	dueDateRangWhere := condition.NewRange[int64]("due_date")
	minVal := int64(12)
	maxVal := int64(1200)
	dueDateRangWhere.Min = &minVal
	dueDateRangWhere.Max = &maxVal

	createAtRT := condition.NewRangeTime("created_at")
	min, _ := time.Parse("2006-05-04 15:02:01", "2026-06-30 20:24:30")
	max, _ := time.Parse("2006-05-04 15:02:01", "2026-07-03 20:24:30")
	createAtRT.Min = &min
	createAtRT.Max = &max

	builder.ConditionWhere([]core.DbCondition{
		categoryExpireWhere,
		dueDateRangWhere,
		createAtRT,
	})

	data := map[string]any{
		"descript": "demo descript",
		"priority": "low",
		"status":   "done",
		"due_date": 12,
	}
	builder.Data(data)
	builder.Delete([]int{1, 2})
	// 构建测试表格
	var tests = []struct {
		name     string
		argsGot  int
		argsWant int
		got      string
		want     string
	}{
		{
			"get Delete()",
			len(builder.GetPreArgs()),
			2,
			strings.Join(builder.GetPreStmt(), " "),
			"DELETE FROM task WHERE id IN (  ?, ? )",
		},
	}
	for _, item := range tests {
		if item.got != item.want {
			t.Errorf("%s :prepare is not equal, want(%s), got(%s)", item.name, item.want, item.got)
		}
		if item.argsGot != item.argsWant {
			t.Errorf("%s :args length is not equal, argsWant(%d), argsGot(%d)", item.name, item.argsWant, item.argsGot)
		}
	}
}
func TestInc(t *testing.T) {
	builder := NewMysqlBuilder(mockTableInfo)
	builder.Field("id,uid,title")
	builder.Where(map[string]any{"id": 1, "title": "testTitle"})

	categoryExpireWhere := condition.NewExpire[string]("category")
	categoryExpireWhere.Expir = "in"
	categoryExpireWhere.Value = []string{"word", "study"}

	dueDateRangWhere := condition.NewRange[int64]("due_date")
	minVal := int64(12)
	maxVal := int64(1200)
	dueDateRangWhere.Min = &minVal
	dueDateRangWhere.Max = &maxVal

	createAtRT := condition.NewRangeTime("created_at")
	min, _ := time.Parse("2006-05-04 15:02:01", "2026-06-30 20:24:30")
	max, _ := time.Parse("2006-05-04 15:02:01", "2026-07-03 20:24:30")
	createAtRT.Min = &min
	createAtRT.Max = &max

	builder.ConditionWhere([]core.DbCondition{
		categoryExpireWhere,
		dueDateRangWhere,
		createAtRT,
	})

	data := map[string]any{
		"descript": "demo descript",
		"priority": "low",
		"status":   "done",
		"due_date": 12,
	}
	builder.Data(data)
	builder.Inc("due_date", 4)
	// 构建测试表格
	var tests = []struct {
		name     string
		argsGot  int
		argsWant int
		got      string
		want     string
	}{
		{
			"get Inc()",
			len(builder.GetPreArgs()),
			9,
			strings.Join(builder.GetPreStmt(), " "),
			"UPDATE task SET due_date = due_date + ? WHERE id = ? AND title = ? AND category IN (  ?, ? ) AND due_date >= ? AND due_date < ? AND created_at >= ? AND created_at < ?",
		},
	}
	for _, item := range tests {
		if item.got != item.want {
			t.Errorf("%s :prepare is not equal, want(%s), got(%s)", item.name, item.want, item.got)
		}
		if item.argsGot != item.argsWant {
			t.Errorf("%s :args length is not equal, argsWant(%d), argsGot(%d)", item.name, item.argsWant, item.argsGot)
		}
	}
}
func TestBuilderUsesDialectQuoting(t *testing.T) {
	builder := NewBuilder(mockTableInfo, dbkit.PostgresDialect{})
	builder.Where(map[string]any{"id": 1}).Dec("due_date", 1)
	sql := strings.Join(builder.GetPreStmt(), " ")
	if !strings.Contains(sql, `"due_date"`) {
		t.Fatalf("postgres quoting missing: %s", sql)
	}
}

func TestDec(t *testing.T) {
	builder := NewMysqlBuilder(mockTableInfo)
	builder.Field("id,uid,title")
	builder.Where(map[string]any{"id": 1, "title": "testTitle"})

	categoryExpireWhere := condition.NewExpire[string]("category")
	categoryExpireWhere.Expir = "in"
	categoryExpireWhere.Value = []string{"word", "study"}

	dueDateRangWhere := condition.NewRange[int64]("due_date")
	minVal := int64(12)
	maxVal := int64(1200)
	dueDateRangWhere.Min = &minVal
	dueDateRangWhere.Max = &maxVal

	createAtRT := condition.NewRangeTime("created_at")
	min, _ := time.Parse("2006-05-04 15:02:01", "2026-06-30 20:24:30")
	max, _ := time.Parse("2006-05-04 15:02:01", "2026-07-03 20:24:30")
	createAtRT.Min = &min
	createAtRT.Max = &max

	builder.ConditionWhere([]core.DbCondition{
		categoryExpireWhere,
		dueDateRangWhere,
		createAtRT,
	})

	data := map[string]any{
		"descript": "demo descript",
		"priority": "low",
		"status":   "done",
		"due_date": 12,
	}
	builder.Data(data)
	builder.Dec("due_date", 4)
	// fmt.Println(builder.GetErr())
	// 构建测试表格
	var tests = []struct {
		name     string
		argsGot  int
		argsWant int
		got      string
		want     string
	}{
		{
			"get Dec()",
			len(builder.GetPreArgs()),
			9,
			strings.Join(builder.GetPreStmt(), " "),
			"UPDATE task SET `due_date` = `due_date` - ? WHERE id = ? AND title = ? AND category IN (  ?, ? ) AND due_date >= ? AND due_date < ? AND created_at >= ? AND created_at < ?",
		},
	}
	for _, item := range tests {
		if item.got != item.want {
			t.Errorf("%s :prepare is not equal, want(%s), got(%s)", item.name, item.want, item.got)
		}
		if item.argsGot != item.argsWant {
			t.Errorf("%s :args length is not equal, argsWant(%d), argsGot(%d)", item.name, item.argsWant, item.argsGot)
		}
	}
}
