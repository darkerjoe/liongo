// +----------------------------------------------------------------------
// | darkerjoe [ TheNightGaveMeBlackEyes,ButIUseThemToSearchForLight ]
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Author: darkerjoe <xujoehall@gmail.com> | <gzxuchao@163.com>
// +----------------------------------------------------------------------
// | Description: 数据库测试入口: 支持 LIONGO_MYSQL_DSN, 不可达时跳过
// +----------------------------------------------------------------------

package db

import (
	"errors"
	"os"
	"testing"

	"github.com/darkerjoe/liongo/internal/x/envx"
)

func TestMain(m *testing.M) {
	// 优先使用完整 DSN: user:pass@tcp(host:port)/dbname?charset=utf8mb4&parseTime=true
	if dsn := envx.String("LIONGO_MYSQL_DSN", ""); dsn != "" {
		MysqlConfig.DSN = dsn
		MysqlConfig.Type = "mysql"
		MysqlConfig.Parames = nil
	} else if user, ok := envx.Lookup("LIONGO_MYSQL_USER"); ok && user != "" {
		// 分项配置: 未提供的项使用默认值
		MysqlConfig.Username = user
		MysqlConfig.Password = envx.String("LIONGO_MYSQL_PASSWORD", "")
		MysqlConfig.Hostname = envx.String("LIONGO_MYSQL_HOST", "127.0.0.1")
		MysqlConfig.Hostport = envx.String("LIONGO_MYSQL_PORT", "3306")
		MysqlConfig.Database = envx.String("LIONGO_MYSQL_DATABASE", "godevelop")
		MysqlConfig.DSN = ""
	} else {
		// 没有提供凭据时跳过整个包, 避免硬编码/误连
		println("skip db tests: set LIONGO_MYSQL_DSN or LIONGO_MYSQL_USER")
		os.Exit(0)
	}

	ins, err := NewMysqlWithConf(&MysqlConfig)
	if err == nil {
		err = ins.ConnTester()
		if err == nil {
			if mysql, ok := ins.(*Mysql); ok {
				err = ensureTaskTable(mysql)
			} else {
				err = errors.New("unexpected db implementation")
			}
		}
		_ = ins.Close()
	}
	if err != nil {
		// CI 无数据库时跳过整个包, 不计为失败
		println("skip db tests: " + err.Error())
		os.Exit(0)
	}

	os.Exit(m.Run())
}

func ensureTaskTable(ins *Mysql) error {
	const schema = `
CREATE TABLE IF NOT EXISTS task (
	id BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
	uid VARCHAR(64) NOT NULL DEFAULT '',
	title VARCHAR(255) NOT NULL DEFAULT '',
	descript TEXT NULL,
	status VARCHAR(32) NOT NULL DEFAULT 'todo',
	priority VARCHAR(32) NOT NULL DEFAULT 'low',
	category VARCHAR(64) NOT NULL DEFAULT '',
	due_date BIGINT NOT NULL DEFAULT 0,
	created_at DATETIME NULL,
	updated_at DATETIME NULL,
	PRIMARY KEY (id),
	UNIQUE KEY uk_task_uid (uid)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4`
	_, err := ins.conn().Exec(schema)
	return err
}
