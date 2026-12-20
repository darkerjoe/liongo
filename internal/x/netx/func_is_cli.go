// +----------------------------------------------------------------------
// | darkerjoe [ TheNightGaveMeBlackEyes,ButIUseThemToSearchForLight ]
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Author: darkerjoe <xujoehall@gmail.com> | <gzxuchao@163.com>
// +----------------------------------------------------------------------
// | Description: FuncIsCli 检查是否命令模式访问
// +----------------------------------------------------------------------
package netx

import (
	"flag"

	"github.com/darkerjoe/liongo/v8/internal/x/envx"
)

// FuncIsCli 检查是否命令模式访问
func FuncIsCli() bool {
	cmd := flag.Bool("cli", false, "Run in command-line mode")
	flag.Parse()

	if *cmd {
		return true
	} else if mode := envx.String("RUN_MODE", ""); mode != "http" {
		return true
	}
	return false
}
