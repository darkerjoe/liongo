// +----------------------------------------------------------------------
// | darkerjoe [ TheNightGaveMeBlackEyes,ButIUseThemToSearchForLight ]
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Author: darkerjoe <xujoehall@gmail.com> | <gzxuchao@163.com>
// +----------------------------------------------------------------------
// | Description: parseSegment 解析路径段函数
// +----------------------------------------------------------------------
package router

import "strings"

// parseSegment 解析路径段函数
// 返回: 是否为参数, 参数名, 正则表达式, 是否可选
func parseSegment(seg string) (isParam bool, name, regex string, isOptional bool) {
	// 处理冒号(:...)语法
	// 格式: :name 或 :name? 或 :name:regex 或 :name:regex?
	if strings.HasPrefix(seg, ":") {
		isParam = true
		// 清除语法标记
		inner := strings.TrimPrefix(seg, ":")
		isOptional = strings.HasSuffix(inner, "?")
		if isOptional {
			inner = strings.TrimSuffix(inner, "?")
		}
		parts := strings.SplitN(inner, ":", 2)
		name = parts[0]
		if len(parts) > 1 {
			regex = parts[1]
		}
		return
	}
	// 处理尖括号(<...>)语法
	// 格式: <name> 或 <name?> 或 <name:regex> 或 <name:regex?>
	if strings.HasPrefix(seg, "<") && strings.HasSuffix(seg, ">") {
		isParam = true
		// 清除语法标记
		inner := strings.TrimSuffix(strings.TrimPrefix(seg, "<"), ">")
		isOptional = strings.HasSuffix(inner, "?")
		parts := strings.SplitN(inner, ":", 2)
		name = parts[0]
		if len(parts) > 1 {
			regex = parts[1]
		}
		return
	}
	return false, "", "", false
}
