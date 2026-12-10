// +----------------------------------------------------------------------
// | darkerjoe [ TheNightGaveMeBlackEyes,ButIUseThemToSearchForLight ]
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Author: darkerjoe <xujoehall@gmail.com> | <gzxuchao@163.com>
// +----------------------------------------------------------------------
// | Description: node 基数树节点(Radix Tree Node)类型
// +----------------------------------------------------------------------
package router

import (
	"github.com/darkerjoe/liongo/apientry"
	"regexp"
)

// node 基数树节点类型
type node struct {
	segment    string                      // 段原始内容(如 ":id" 或 "users")
	paramName  string                      // 纯净参数名(如 "id")，仅当 isParam 为 true 时有效
	isParam    bool                        // 是否为参数节点
	isOptional bool                        // 是否可选
	regex      *regexp.Regexp              // 自定义正则（仅参数节点使用）
	wildcard   bool                        // 是否通配符（匹配剩余所有）
	handlers   map[string]apientry.Handler // 方法 -> handler
	rule       Rule                        // 节点对应的路由规则
	children   []*node                     // 子节点
}
