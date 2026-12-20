// +----------------------------------------------------------------------
// | darkerjoe [ TheNightGaveMeBlackEyes,ButIUseThemToSearchForLight ]
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Author: darkerjoe <xujoehall@gmail.com> | <gzxuchao@163.com>
// +----------------------------------------------------------------------
// | Description: mysql_test MySQL驱动测试文件
// +----------------------------------------------------------------------

package db

import (
	"testing"
	"time"

	"github.com/darkerjoe/liongo/v8/core"
	"github.com/darkerjoe/liongo/v8/internal/db/condition"
	"github.com/darkerjoe/liongo/v8/internal/db/internal"
)

// 模拟 MysqlOpts
// 凭据不写死: 由 TestMain 从环境变量注入(LIONGO_MYSQL_DSN 或 LIONGO_MYSQL_USER/PASSWORD)
var MysqlConfig = internal.MysqlOpts{
	Type:     "mysql",
	DSN:      "",
	Hostname: "127.0.0.1",
	Database: "godevelop",
	Username: "",
	Password: "",
	Hostport: "3306",
	Prefix:   "",
	Parames:  []string{"charset", "utf8mb4", "parseTime", "true", "loc", "UTC"},
}

// var mysqlIns, _ = NewMysqlWithConf(MysqlConfig)

func TestNewMysqlWithConf(t *testing.T) {
	ins, err := NewMysqlWithConf(&MysqlConfig)
	if err != nil {
		t.Errorf("NewMysqlWithConf(MysqlConfig) is error: %v", err)
	}
	ins.Close()
}

//	func TestNewMysqlWithFile(t *testing.T) {
//		confPath := ""
//	}
func TestConnTester(t *testing.T) {
	ins, err := NewMysqlWithConf(&MysqlConfig)
	if err != nil {
		t.Errorf("NewMysqlWithConf(MysqlConfig) is error: %v", err)
	}
	if err := ins.ConnTester(); err != nil {
		t.Errorf("ConnTester() is error: %v", err)
	}
	if err := ins.Close(); err != nil {
		t.Errorf("Close() is error: %v", err)
	}
}

// ---------- 不必每次执行测试都新增行
// ---------- 注释代码请不要删除
// func TestInsert(t *testing.T) {
// 	ins, err := NewMysqlWithConf(MysqlConfig)
// 	if err != nil {
// 		t.Errorf("NewMysqlWithConf(MysqlConfig) is error: %v", err)
// 	}
// 	defer ins.Close()

// 	data := map[string]any{
// 		// "uid"      : "xxx",
// 		"uid"      : "xxx 2",
// 		"title"    : "test title 1",
// 		"descript" : "test descript 1",
// 		"status"   : "todo",
// 		"priority" : "low",
// 		"category" : "test",
// 		"due_date" : 12,
// 		"create_at": time.Now(),
// 	}
// 	if _, err := ins.Table("task").Insert(data); err != nil {
// 		t.Errorf("Insert(%v) is error: %v", data, err)
// 	}
// }
// func TestInserts(t *testing.T) {
// 	ins, err := NewMysqlWithConf(MysqlConfig)
// 	if err != nil {
// 		t.Errorf("NewMysqlWithConf(MysqlConfig) is error: %v", err)
// 	}
// 	defer func ()  {ins.Close()}()

//		data := []map[string]any{}
//		status   := []string{"todo", "inprogress", "done"}
//		priority := []string{"low", "medium", "hight"}
//		category := []string{"work", "study", "other"}
//		for i := 1; i <= 3; i ++ {
//			item := map[string]any{
//				"uid"      : fmt.Sprintf("xxx %d", i),
//				"title"    : fmt.Sprintf("test title %d", i),
//				"descript" : fmt.Sprintf("test descript %d", i),
//				"status"   : status[i-1],
//				"priority" : priority[i-1],
//				"category" : category[i-1],
//				"due_date" : 12 + i,
//				"create_at": time.Now(),
//			}
//			data = append(data, item)
//		}
//		ids, err := ins.Table("task").Inserts(data)
//		fmt.Println(ids)
//		if err != nil {
//			t.Errorf("Inserts(data) is error: %v", err)
//		}
//	}
func TestUpdate(t *testing.T) {
	ins, err := NewMysqlWithConf(&MysqlConfig)
	if err != nil {
		t.Errorf("NewMysqlWithConf(MysqlConfig) is error: %v", err)
	}
	defer func() { ins.Close() }()

	ins.Table("task").Where(map[string]any{"id": 1}).Data(map[string]any{"descript": "update to test ddd"})
	if _, err := ins.Update(nil); err != nil {
		t.Errorf("Update() is error: %v", err)
	}
}
func TestFind(t *testing.T) {
	ins, err := NewMysqlWithConf(&MysqlConfig)
	if err != nil {
		t.Errorf("NewMysqlWithConf(MysqlConfig) is error: %v", err)
	}
	defer func() { ins.Close() }()
	ins.Table("task")

	ins.Field("id,uid,title").Order(map[string]string{"id": "asc", "title": "DESC", "due_date": "desc", "spy": "desc"}, true).Where(map[string]any{"id": 1, "title": "testTitle"})

	categoryExpireWhere := condition.NewExpire[string]("category")
	categoryExpireWhere.Expir = "in"
	categoryExpireWhere.Value = []string{"word", "study"}

	dueDateRangWhere := condition.NewRange[int64]("due_date")
	minVal := int64(6)
	maxVal := int64(13)
	dueDateRangWhere.Min = &minVal
	dueDateRangWhere.Max = &maxVal
	createAtRT := condition.NewRangeTime("created_at")
	min, _ := time.Parse("2006-05-04 15:02:01", "2026-06-30 20:24:30")
	max, _ := time.Parse("2006-05-04 15:02:01", "2026-07-10 20:24:30")
	createAtRT.Min = &min
	createAtRT.Max = &max

	ins.Condition([]core.DbCondition{
		categoryExpireWhere,
		dueDateRangWhere,
		createAtRT,
	})

	if _, err := ins.Find(); err != nil {
		t.Errorf("Find() is error: %v", err)
	}
}
func TestSelect(t *testing.T) {
	ins, err := NewMysqlWithConf(&MysqlConfig)
	if err != nil {
		t.Errorf("NewMysqlWithConf(MysqlConfig) is error: %v", err)
	}
	defer func() { ins.Close() }()

	ins.Table("task")

	ins.Field("id,uid,title").Order(map[string]string{"id": "asc", "title": "DESC", "due_date": "desc", "spy": "desc"}, true).Where(map[string]any{"id": 1, "title": "testTitle"})

	categoryExpireWhere := condition.NewExpire[string]("category")
	categoryExpireWhere.Expir = "in"
	categoryExpireWhere.Value = []string{"word", "study"}

	dueDateRangWhere := condition.NewRange[int64]("due_date")
	minVal := int64(6)
	maxVal := int64(13)
	dueDateRangWhere.Min = &minVal
	dueDateRangWhere.Max = &maxVal
	createAtRT := condition.NewRangeTime("created_at")
	min, _ := time.Parse("2006-05-04 15:02:01", "2026-06-30 20:24:30")
	max, _ := time.Parse("2006-05-04 15:02:01", "2026-07-10 20:24:30")
	createAtRT.Min = &min
	createAtRT.Max = &max

	ins.Condition([]core.DbCondition{
		categoryExpireWhere,
		dueDateRangWhere,
		createAtRT,
	})

	if _, err := ins.Select(); err != nil {
		t.Errorf("Find() is error: %v", err)
	}
}
