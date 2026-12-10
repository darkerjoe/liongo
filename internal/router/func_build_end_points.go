// +----------------------------------------------------------------------
// | darkerjoe [ TheNightGaveMeBlackEyes,ButIUseThemToSearchForLight ]
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Author: darkerjoe <xujoehall@gmail.com> | <gzxuchao@163.com>
// +----------------------------------------------------------------------
// | Description: buildEndPoints 生成终点节点
// +----------------------------------------------------------------------
package router

import (
	"github.com/darkerjoe/liongo/apientry"
	"regexp"
)

func buildEndPoints(root *node, segments []string) []*node {
	// 根路由(空模式)只有 root 一个终点
	if len(segments) == 0 {
		return []*node{root}
	}
	// endpoints 用于记录可以作为终点的节点(支持可选参数)
	endpoints := []*node{}
	cur := root
	for _, seg := range segments {
		// 处理通配符
		if seg == "*" {
			// 通配符必须出现在最后一段
			child := &node{
				segment:  "*",
				wildcard: true,
				handlers: make(map[string]apientry.Handler),
			}
			cur.children = append(cur.children, child)
			cur = child
			// 通配符总是终点
			endpoints = append(endpoints, cur)
			break
		}
		// 解析段
		isParam, paramName, regexExpr, isOptional := parseSegment(seg)
		// 查找是否已有子节点
		var child *node
		for _, c := range cur.children {
			if c.segment == seg && c.isParam == isParam && c.isOptional == isOptional {
				child = c
				break
			}
		}
		if child == nil {
			child = &node{
				segment:    seg,
				paramName:  paramName,
				isParam:    isParam,
				isOptional: isOptional,
				handlers:   make(map[string]apientry.Handler),
			}
			if isParam && regexExpr != "" {
				child.regex = regexp.MustCompile("^" + regexExpr + "$")
			}
			cur.children = append(cur.children, child)
		}
		cur = child
		// 如果该段可选，则当前节点可以作为终点
		if isOptional {
			endpoints = append(endpoints, cur)
		}
	}
	// 最后一个段（无论是否可选）总是终点
	endpoints = append(endpoints, cur)
	return endpoints
}
