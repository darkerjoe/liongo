// +----------------------------------------------------------------------
// | darkerjoe [ TheNightGaveMeBlackEyes,ButIUseThemToSearchForLight ]
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Author: darkerjoe <xujoehall@gmail.com> | <gzxuchao@163.com>
// +----------------------------------------------------------------------
// | Description: DriverParent 驱动父类
// +----------------------------------------------------------------------

package internal

import (
	"context"
	"database/sql"

	"github.com/darkerjoe/liongo/v8/internal/x/filex"
)

type DriverParent struct {
	Db  *sql.DB
	Ctx context.Context
}

// 返回 sql.DB 对象
func (dp *DriverParent) DB() *sql.DB {
	return dp.Db
}

// ConnTester 连接测试器
// 仅做探活, 不关闭连接池(原实现 Ping 后 Close, 会导致后续查询失败)
func (dp *DriverParent) ConnTester() error {
	return dp.DB().Ping()
}

// Close 关闭 DB 连接
func (dp *DriverParent) Close() error {
	if err := dp.DB().Close(); err != nil {
		return err
	}
	return nil
}

// LoadOpt 加载配置文件内容
func (dp *DriverParent) LoadOpt(optpath string, v any) error {
	result, err := filex.FuncLoadFile(optpath)
	if err != nil {
		return err
	}
	return filex.FuncLoadParse(result.Data, v)
}
