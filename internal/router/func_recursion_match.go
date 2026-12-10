// +----------------------------------------------------------------------
// | darkerjoe [ TheNightGaveMeBlackEyes,ButIUseThemToSearchForLight ]
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Author: darkerjoe <xujoehall@gmail.com> | <gzxuchao@163.com>
// +----------------------------------------------------------------------
// | Description: recursionMatch 递归匹配
// +----------------------------------------------------------------------
package router

import (
	"github.com/darkerjoe/liongo/internal/entry/api"
	"strings"
)

func recursionMatch(
	method string,
	segments []string,
	node *node,
	idx int,
	params map[string]string,
) (bool, api.Handler, Rule, map[string]string) {
	var matchHandler api.Handler
	var matchRule Rule
	matched := false
	// 检查当前节点是否有处理函数(且请求方法匹配)
	if h, ok := node.handlers[method]; ok {
		matchHandler = h
		// 同步取出规则, 否则扩展规则(Default/Domain/Header...)不会生效
		matchRule = node.rule
		matched = true
		// 注: 优先完全匹配, 因此不立即返回，而是继续匹配更长的路径
	}
	// 如果已经用完所有段
	if idx >= len(segments) {
		// 如果当前节点有通配符子节点，尝试匹配剩余
		for _, child := range node.children {
			if child.wildcard {
				// 通配符匹配所有剩余，无剩余段时匹配空
				if h, ok := child.handlers[method]; ok {
					matchHandler = h
					matchRule = child.rule
					matched = true
					// 不收集参数(通配符不设置参数)
					return matched, matchHandler, matchRule, params
				}
			}
		}
		// 没有更多段，返回当前匹配结果(注: 可能为 nil)
		return matched, matchHandler, matchRule, params
	}
	seg := segments[idx]
	// 先尝试静态匹配
	for _, child := range node.children {
		if child.isParam || child.wildcard {
			continue
		}
		if child.segment == seg {
			matched, matchHandler, matchRule, params = recursionMatch(method, segments, child, idx+1, params)
			if matched {
				return matched, matchHandler, matchRule, params
			}
		}
	}
	// 再尝试参数匹配
	for _, child := range node.children {
		if !child.isParam || child.wildcard {
			continue
		}
		// 如果是可选参数，但当前段为空？实际上段不会为空，因为 split 会过滤空
		// 检查正则约束
		if child.regex != nil && !child.regex.MatchString(seg) {
			continue
		}
		// 保存参数
		params[child.paramName] = seg
		matched, matchHandler, matchRule, params = recursionMatch(method, segments, child, idx+1, params)
		if matched {
			return matched, matchHandler, matchRule, params
		}
		// 如果匹配失败，删除参数(执行回溯)
		delete(params, child.paramName)
	}
	// 尝试通配符匹配(必须匹配剩余所有段)
	for _, child := range node.children {
		if child.wildcard {
			// 通配符匹配剩余所有，包括当前段及之后所有段
			if h, ok := child.handlers[method]; ok {
				matchHandler = h
				matchRule = child.rule
				matched = true
				// 将剩余部分作为一个整体参数?
				remaining := strings.Join(segments[idx:], "/")
				params["*"] = remaining
				return matched, matchHandler, matchRule, params
			}
		}
	}
	// note:
	// 1. 如果当前节点有 handler 且后续都是可选参数节点？已在前面处理，因为可选参数节点在匹配时会匹配空，但这里段不为空，所以不会走到
	// 2. 处理可选参数：如果当前节点有 handler，并且之后的节点都是可选的，且路径已结束？这已经在最上面的 idx>=len(segments) 处理了。
	// 3. 但如果 idx < len(segments) 且当前节点有 handler，我们不能直接返回，因为可能还有更深匹配。
	return matched, matchHandler, matchRule, params
}
