// +----------------------------------------------------------------------
// | darkerjoe [ TheNightGaveMeBlackEyes,ButIUseThemToSearchForLight ]
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Author: darkerjoe <xujoehall@gmail.com> | <gzxuchao@163.com>
// +----------------------------------------------------------------------
// | Description: FuncIsDir 检查是否合法目录
// +----------------------------------------------------------------------
package filex

import "os"

// FuncIsDir 检查是否合法目录
func FuncIsDir(path string) bool {
	dir, err := os.Stat(path)
	if err != nil {
		return false
	}
	return dir.IsDir()
}
