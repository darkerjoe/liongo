// +----------------------------------------------------------------------
// | darkerjoe [ TheNightGaveMeBlackEyes,ButIUseThemToSearchForLight ]
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Author: darkerjoe <xujoehall@gmail.com> | <gzxuchao@163.com>
// +----------------------------------------------------------------------
// | Description: 日志级别定义文件
// +----------------------------------------------------------------------
package logger

import "log/slog"

// create customer slog.Level
const (
	LevelTrace     = slog.Level(-8) // Before Debug(-4) level, so defin Trace level value=-8
	LevelNotice    = slog.Level(1)  // Between Info(0) and Warn(4) level, so defin Notice value=1
	LevelFatal     = slog.Level(12) // After Error(8) level, so defin Fatal value=12, interval of 4
	LevelEmergency = slog.Level(16) // After Fatal level, so defin Emergency log value=16, interval of 4
)

// customer Level to string map
var CustomLevelName = map[slog.Leveler]string{
	LevelTrace:     "Trace",
	LevelNotice:    "Notice",
	LevelFatal:     "Fatal",
	LevelEmergency: "Emergency",
}

// string key to slog.Level map
var LevelNameToLevelType = map[string]slog.Level{
	"trace":     LevelTrace,
	"debug":     slog.LevelDebug,
	"info":      slog.LevelInfo,
	"notice":    LevelNotice,
	"warn":      slog.LevelWarn,
	"error":     slog.LevelError,
	"fatal":     LevelFatal,
	"emergency": LevelEmergency,
}
