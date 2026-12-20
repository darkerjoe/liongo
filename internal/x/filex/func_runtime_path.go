// +----------------------------------------------------------------------
// | darkerjoe [ TheNightGaveMeBlackEyes,ButIUseThemToSearchForLight ]
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Author: darkerjoe <xujoehall@gmail.com> | <gzxuchao@163.com>
// +----------------------------------------------------------------------
// | Description: FuncSourcePath|FuncRutimePath 运行时路径处理函数
// +----------------------------------------------------------------------
package filex

import (
	"os"
	"path/filepath"
	"runtime"
	"strings"

	"github.com/darkerjoe/liongo/v8/internal/x/envx"
)

// FuncSourceDir 返回当前源文件的绝对路径
func FuncSourcePath() string {
	_, filename, _, ok := runtime.Caller(1) // skip=1 跳过本函数本身
	if !ok {
		return ""
	}
	dir := filepath.Dir(filename)
	abs, _ := filepath.Abs(dir)
	return abs
}

// FuncRutimePath 返回兼容 run/build 模式的运行时目录路径
// 如果直接运行, 拿到的并不是入口文件的路径, 而是当前包(helper)的路径
func FuncRutimePath() string {
	// ---------- go build
	// 取得当前执行文件的绝对路径
	exePath, _ := os.Executable() // 忽略错误
	// ---------- go run
	// 取得系统临时目录
	tmpDir := envx.String("TEMP", "")
	if tmpDir == "" {
		tmpDir = envx.String("TMP", "")
	}
	tmpPath, _ := filepath.EvalSymlinks(tmpDir)
	// 使用 runtime.Caller 取得执行文件目录
	_, filename, _, _ := runtime.Caller(0)
	calPath := filepath.Dir(filename)

	// 通过判断运行模式决定返回结果
	if strings.Contains(exePath, tmpPath) {
		return calPath
	}
	return exePath
}
