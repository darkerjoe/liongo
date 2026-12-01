// +----------------------------------------------------------------------
// | darkerjoe [ TheNightGaveMeBlackEyes,ButIUseThemToSearchForLight ]
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Author: darkerjoe <xujoehall@gmail.com> | <gzxuchao@163.com>
// +----------------------------------------------------------------------
// | Description: FuncFileExt 返回文件后缀名称, 不包含 "." 号.
// +----------------------------------------------------------------------
package filex

import "path/filepath"

func FuncFileExt(filename string) string {
	if !FuncIsFile(filename) {
		return ""
	}
	return filepath.Ext(filename)[1:]
}
