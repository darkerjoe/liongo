// +----------------------------------------------------------------------
// | darkerjoe [ TheNightGaveMeBlackEyes,ButIUseThemToSearchForLight ]
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Author: darkerjoe <xujoehall@gmail.com> | <gzxuchao@163.com>
// +----------------------------------------------------------------------
// | Description: LogHook 日志钩子契约
// +----------------------------------------------------------------------
package core

// LogHook 日志钩子
// 日志达到条件时被调用, 用于桥接通知/指标等副作用;
// 实现方不得阻塞, 不得 panic(框架会隔离 panic)
type LogHook interface {
	// Name 返回钩子名称
	Name() string
	// OnRecord 处理一条日志
	// level 为大写等级名(TRACE/DEBUG/INFO/NOTICE/WARN/ERROR/FATAL/EMERGENCY)
	OnRecord(level string, msg string, attrs map[string]any)
}
