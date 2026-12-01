// +----------------------------------------------------------------------
// | darkerjoe [ TheNightGaveMeBlackEyes,ButIUseThemToSearchForLight ]
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Author: darkerjoe <xujoehall@gmail.com> | <gzxuchao@163.com>
// +----------------------------------------------------------------------
// | Description: buildLawPath 创建可用的 Path
// +----------------------------------------------------------------------
package router

import (
	"path/filepath"
	"strings"
)

// buildLawPath 创建可用的 Path
func buildLawPath(rawPath string) string {
	rawExt := filepath.Ext(rawPath)
	if rawExt == "" {
		return rawPath
	}
	return strings.TrimSuffix(rawPath, rawExt)
}
