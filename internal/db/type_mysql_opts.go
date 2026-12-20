// +----------------------------------------------------------------------
// | darkerjoe [ TheNightGaveMeBlackEyes,ButIUseThemToSearchForLight ]
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Author: darkerjoe <xujoehall@gmail.com> | <gzxuchao@163.com>
// +----------------------------------------------------------------------
// | Description: MysqlOpts 类型别名
// +----------------------------------------------------------------------
package db

import "github.com/darkerjoe/liongo/v8/internal/db/internal"

// MysqlOpts MySQL 驱动配置
// 类型别名, 便于门面包转发给外部使用方
// (内层 internal 只能被 internal/db 子树导入, 故在这里做一次导出)
type MysqlOpts = internal.MysqlOpts
