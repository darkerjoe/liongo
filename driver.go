// +----------------------------------------------------------------------
// | darkerjoe [ TheNightGaveMeBlackEyes,ButIUseThemToSearchForLight ]
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Author: darkerjoe <xujoehall@gmail.com> | <gzxuchao@163.com>
// +----------------------------------------------------------------------
// | Description: 内置驱动聚合入口
// +----------------------------------------------------------------------
package liongo

// 内置驱动: 通过 blank import 触发各驱动的 init() 完成注册
// 新增内置驱动时, 只需在此追加一行
import (
	_ "github.com/darkerjoe/liongo/internal/cache"
	_ "github.com/darkerjoe/liongo/internal/cache/file"
	_ "github.com/darkerjoe/liongo/internal/cookie"
	_ "github.com/darkerjoe/liongo/internal/db"
	_ "github.com/darkerjoe/liongo/internal/filesystem/local"
	_ "github.com/darkerjoe/liongo/internal/filesystem/oss"
	_ "github.com/darkerjoe/liongo/internal/filesystem/s3"
	_ "github.com/darkerjoe/liongo/internal/lang"
	_ "github.com/darkerjoe/liongo/internal/logger"
	_ "github.com/darkerjoe/liongo/internal/notifier/email"
	_ "github.com/darkerjoe/liongo/internal/notifier/webhook"
	_ "github.com/darkerjoe/liongo/internal/oauth/introspection"
	_ "github.com/darkerjoe/liongo/internal/oauth/jwt"
	_ "github.com/darkerjoe/liongo/internal/oauth/static"
	_ "github.com/darkerjoe/liongo/internal/request"
	_ "github.com/darkerjoe/liongo/internal/response"
	_ "github.com/darkerjoe/liongo/internal/session/memory"
	_ "github.com/darkerjoe/liongo/internal/session/redis"
	_ "github.com/darkerjoe/liongo/internal/validate"
)
