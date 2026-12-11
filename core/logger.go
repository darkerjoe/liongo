// +----------------------------------------------------------------------
// | darkerjoe [ TheNightGaveMeBlackEyes,ButIUseThemToSearchForLight ]
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Author: darkerjoe <xujoehall@gmail.com> | <gzxuchao@163.com>
// +----------------------------------------------------------------------
// | Description: Log 日志接口
// +----------------------------------------------------------------------
package core

import (
	"context"
	"fmt"
)

type Logger interface {
	// 切换日志驱动类型
	// Channel(typ string) LogDriver
	// 日志内容写入文件
	Write() error
	// 刷新缓冲区
	Flush() error
	// 关闭驱动句柄
	Close() error
	// 记录日志, 需提供日志级别, 建议使用快捷方法
	Record(typ string, msg string, args ...any) bool
	// 快捷方法: Trace 级别日志
	Trace(msg string, args ...any)
	// 快捷方法: Debug 级别日志
	Debug(msg string, args ...any)
	// 快捷方法: Info 级别日志
	Info(msg string, args ...any)
	// 快捷方法: Notice 级别日志
	Notice(msg string, args ...any)
	// 快捷方法: Warn 级别日志
	Warn(msg string, args ...any)
	// 快捷方法: Error 级别日志
	Error(msg string, args ...any)
	// 快捷方法: Fatal 级别日志
	Fatal(msg string, args ...any)
	// 快捷方法: Emergency 级别日志
	Emergency(msg string, args ...any)
	// AddHook 注册日志钩子(并发安全, 异步执行)
	AddHook(hook LogHook)
}

// LogHook 日志钩子契约
type LogHook interface {
	// Name 返回钩子名称
	Name() string
	// OnRecord 处理一条日志
	// level 为大写等级名(TRACE/DEBUG/INFO/NOTICE/WARN/ERROR/FATAL/EMERGENCY)
	OnRecord(level string, msg string, attrs map[string]any)
}

// ----- 注册日志组件
// LoggerFactory 工厂函数类型：接收配置，返回组件实例
type LoggerFactory func(ctx context.Context, config map[string]any) (Logger, error)

// loggerStore 日志组件注册存储
var loggerStore = make(map[string]LoggerFactory)

// RegisterLogger 注册日志组件
func RegisterLogger(name string, factory LoggerFactory) {
	if _, exists := loggerStore[name]; exists {
		panic(fmt.Sprintf("the Logger component %s already registered", name))
	}
	loggerStore[name] = factory
}

// NewLogger 选择请求组件并返回实例化对象
func NewLogger(name string, ctx context.Context, config map[string]any) (Logger, error) {
	if fn, ok := loggerStore[name]; ok {
		return fn(ctx, config)
	}
	return nil, fmt.Errorf("the Logger component %s not found", name)
}
