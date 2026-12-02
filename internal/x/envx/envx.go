// +----------------------------------------------------------------------
// | darkerjoe [ TheNightGaveMeBlackEyes,ButIUseThemToSearchForLight ]
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Author: darkerjoe <xujoehall@gmail.com> | <gzxuchao@163.com>
// +----------------------------------------------------------------------
// | Description: envx 环境变量读写工具(仅标准库)
// +----------------------------------------------------------------------
package envx

import (
	"os"
	"strconv"
	"strings"
	"time"
)

// Lookup 读取环境变量, 可区分"未设置"与"设置为空串"
func Lookup(key string) (string, bool) {
	return os.LookupEnv(key)
}

// String 读取字符串, 未设置或为空时返回默认值
func String(key, def string) string {
	if value, ok := os.LookupEnv(key); ok && value != "" {
		return value
	}
	return def
}

// Int 读取整数, 未设置或格式非法时返回默认值
func Int(key string, def int) int {
	value, ok := os.LookupEnv(key)
	if !ok || value == "" {
		return def
	}
	number, err := strconv.Atoi(strings.TrimSpace(value))
	if err != nil {
		return def
	}
	return number
}

// Bool 读取布尔值, 未设置或格式非法时返回默认值
// 支持 true/false/1/0/yes/no/on/off(大小写不敏感)
func Bool(key string, def bool) bool {
	value, ok := os.LookupEnv(key)
	if !ok || value == "" {
		return def
	}
	switch strings.ToLower(strings.TrimSpace(value)) {
	case "yes", "on", "y":
		return true
	case "no", "off", "n":
		return false
	}
	flag, err := strconv.ParseBool(strings.TrimSpace(value))
	if err != nil {
		return def
	}
	return flag
}

// Duration 读取时长(如 5s/100ms), 未设置或格式非法时返回默认值
func Duration(key string, def time.Duration) time.Duration {
	value, ok := os.LookupEnv(key)
	if !ok || value == "" {
		return def
	}
	duration, err := time.ParseDuration(strings.TrimSpace(value))
	if err != nil {
		return def
	}
	return duration
}

// Set 写入环境变量(主要供工具与测试使用)
func Set(key, value string) error {
	return os.Setenv(key, value)
}

// Unset 删除环境变量
func Unset(key string) error {
	return os.Unsetenv(key)
}
