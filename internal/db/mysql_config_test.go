// +----------------------------------------------------------------------
// | darkerjoe [ TheNightGaveMeBlackEyes,ButIUseThemToSearchForLight ]
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Author: darkerjoe <xujoehall@gmail.com> | <gzxuchao@163.com>
// +----------------------------------------------------------------------
// | Description: MySQL 驱动配置加载单元测试
// +----------------------------------------------------------------------

package db

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

// 复用在 mysql_test.go 中定义的 MysqlConfig
func configMap() map[string]any {
	return map[string]any{
		"hostname": MysqlConfig.Hostname,
		"hostport": MysqlConfig.Hostport,
		"database": MysqlConfig.Database,
		"username": MysqlConfig.Username,
		"password": MysqlConfig.Password,
		"parames":  MysqlConfig.Parames,
	}
}

func TestNewMysqlWithMap(t *testing.T) {
	ins, err := NewMysql(configMap())
	if err != nil {
		t.Fatalf("NewMysql(map) error: %v", err)
	}
	defer ins.Close()
	if ins.opts.Database != MysqlConfig.Database {
		t.Errorf("Database = %q, want %q", ins.opts.Database, MysqlConfig.Database)
	}
}

func TestNewMysqlWithOptFile(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "db.json")
	data, err := json.Marshal(configMap())
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, data, 0644); err != nil {
		t.Fatal(err)
	}

	ins, err := NewMysql(map[string]any{"optpath": path})
	if err != nil {
		t.Fatalf("NewMysql(optpath) error: %v", err)
	}
	defer ins.Close()
}

func TestNewMysqlInvalidConfig(t *testing.T) {
	if _, err := NewMysql(map[string]any{}); err == nil {
		t.Error("空配置应返回错误")
	}
	if _, err := NewMysql(map[string]any{"optpath": ""}); err == nil {
		t.Error("空 optpath 应返回错误")
	}
	if _, err := NewMysql(map[string]any{"optpath": 123}); err == nil {
		t.Error("非字符串 optpath 应返回错误")
	}

	dir := t.TempDir()
	bad := filepath.Join(dir, "bad.json")
	if err := os.WriteFile(bad, []byte("{bad json"), 0644); err != nil {
		t.Fatal(err)
	}
	if _, err := NewMysql(map[string]any{"optpath": bad}); err == nil {
		t.Error("坏 JSON 应返回错误")
	}
	if _, err := NewMysql(map[string]any{"optpath": filepath.Join(dir, "none.json")}); err == nil {
		t.Error("文件不存在应返回错误")
	}
}

func TestTableNotFoundPanics(t *testing.T) {
	ins, err := NewMysqlWithConf(&MysqlConfig)
	if err != nil {
		t.Fatal(err)
	}
	defer ins.Close()

	defer func() {
		if recover() == nil {
			t.Error("Table(不存在的表) 应 panic")
		}
	}()
	ins.Table("liongo_table_not_exists")
}

func TestConnTesterKeepsConn(t *testing.T) {
	ins, err := NewMysqlWithConf(&MysqlConfig)
	if err != nil {
		t.Fatal(err)
	}
	defer ins.Close()

	if err := ins.ConnTester(); err != nil {
		t.Fatalf("ConnTester() error: %v", err)
	}
	// 探活之后连接池应仍然可用
	if _, err := ins.Table("task").Field("id").Find(); err != nil {
		t.Fatalf("ConnTester 之后查询失败: %v", err)
	}
}
