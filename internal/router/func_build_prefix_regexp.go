// +----------------------------------------------------------------------
// | darkerjoe [ TheNightGaveMeBlackEyes,ButIUseThemToSearchForLight ]
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Author: darkerjoe <xujoehall@gmail.com> | <gzxuchao@163.com>
// +----------------------------------------------------------------------
// | Description: BuildPrefixRegexp 根据模式表达式创建正则
// +----------------------------------------------------------------------
package router

import (
	"strings"
)

// BuildPrefixRegexp 根据模式表达式创建正则
func BuildPrefixRegexp(pattern string) (regexpExpr string, paramNames []string) {
	// ----- 分解模式表达式
	// 分割模式表达式
	rawSegments := strings.Split(pattern, "/")
	// 清理后的合法表达式
	lawSegments := []string{}
	for _, seg := range rawSegments {
		if seg != "" {
			lawSegments = append(lawSegments, seg)
		}
	}
	// 判断表达式最终是否为空
	if len(lawSegments) == 0 {
		return
	}
	// ----- 生成正则表达式
	regexpExpr = "^" // 正则字符前缀
	for _, seg := range lawSegments {
		// 再次判断是否为空: 预防极端情况
		if seg == "" {
			continue
		}
		// ----- 处理模式
		var param string
		if strings.HasPrefix(seg, "<") && strings.HasSuffix(seg, ">") {
			// 提取定义值: 清除 "<" 和 ">" 号
			param = strings.TrimPrefix(strings.TrimSuffix(seg, ">"), "<")
		} else {
			param = seg
		}
		paramNames = append(paramNames, param)
		regexpExpr = regexpExpr + "/([^/]+)"
	}
	return regexpExpr, paramNames
}
