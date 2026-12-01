// +----------------------------------------------------------------------
// | darkerjoe [ TheNightGaveMeBlackEyes,ButIUseThemToSearchForLight ]
// +----------------------------------------------------------------------
// | Copyright (c) 2019~2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Author: darkerjoe <gzxuchao@163.com>
// +----------------------------------------------------------------------
// | Description: 数据库测试入口: 支持 LIONGO_MYSQL_DSN, 不可达时跳过
// +----------------------------------------------------------------------
package db

import (
	"os"
	"testing"
)

func TestMain(m *testing.M) {
	// 环境变量优先: 形如 user:pass@tcp(host:port)/dbname?charset=utf8mb4&parseTime=true
	if dsn := os.Getenv("LIONGO_MYSQL_DSN"); dsn != "" {
		MysqlConfig.DSN = dsn
		MysqlConfig.Type = "mysql"
		MysqlConfig.Parames = nil
	}

	ins, err := NewMysqlWithConf(&MysqlConfig)
	if err == nil {
		err = ins.ConnTester()
		_ = ins.Close()
	}
	if err != nil {
		// CI 无数据库时跳过整个包, 不计为失败
		println("skip db tests: " + err.Error())
		os.Exit(0)
	}

	os.Exit(m.Run())
}
