// +----------------------------------------------------------------------
// | darkerjoe [ TheNightGaveMeBlackEyes,ButIUseThemToSearchForLight ]
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Author: darkerjoe <xujoehall@gmail.com> | <gzxuchao@163.com>
// +----------------------------------------------------------------------
// | Description: 组件注册
// +----------------------------------------------------------------------
package logger

import (
	"context"

	"github.com/darkerjoe/liongo/v8/core"
)

func init() {
	// 注册文件日志
	core.RegisterLogger("file", func(ctx context.Context, config map[string]any) (core.Logger, error) {
		return NewFile(ctx, config), nil
	})
	// 注册邮件日志
	core.RegisterLogger("email", func(ctx context.Context, config map[string]any) (core.Logger, error) {
		return NewEmail(ctx, config), nil
	})
}
