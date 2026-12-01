// +----------------------------------------------------------------------
// | darkerjoe [ TheNightGaveMeBlackEyes,ButIUseThemToSearchForLight ]
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Author: darkerjoe <xujoehall@gmail.com> | <gzxuchao@163.com>
// +----------------------------------------------------------------------
// | Description: ParseUrlPattern 根据用户配置规则解析 URL.path 的具体值
// +----------------------------------------------------------------------
package netx

import (
	"errors"
	"fmt"
	"net/url"
	"strings"
)

func ParseUrlPattern(pattern, path string) (entry, controller, action string, params url.Values, err error) {
	// 去除首尾斜杠，并按 / 分割
	pattern = strings.Trim(pattern, "/")
	path = strings.Trim(path, "/")
	patternSegs := strings.Split(pattern, "/")
	pathSegs := strings.Split(path, "/")
	// 查找占位符在模式中的位置
	var entryIdx, controllerIdx, actionIdx = -1, -1, -1
	for i, seg := range patternSegs {
		switch seg {
		case "<entry>":
			entryIdx = i
		case "<controller>":
			controllerIdx = i
		case "<action>":
			actionIdx = i
		}
	}
	if entryIdx == -1 || controllerIdx == -1 || actionIdx == -1 {
		return "", "", "", nil, errors.New("pattern must contain <entry>, <controller>, <action>")
	}
	// 检查路径段数是否足够
	if len(pathSegs) < len(patternSegs) {
		return "", "", "", nil, fmt.Errorf("path has fewer segments than pattern (need %d, got %d)", len(patternSegs), len(pathSegs))
	}
	// 匹配模式中非占位符的静态段
	for i, pSeg := range patternSegs {
		if pSeg != "<entry>" && pSeg != "<controller>" && pSeg != "<action>" {
			if pSeg != pathSegs[i] {
				return "", "", "", nil, fmt.Errorf("segment mismatch at position %d: expected %q, got %q", i, pSeg, pathSegs[i])
			}
		}
	}
	// 提取三个核心值
	entry = pathSegs[entryIdx]
	controller = pathSegs[controllerIdx]
	action = pathSegs[actionIdx]
	// 剩余部分作为 params（从模式段数之后的所有路径段）
	if len(pathSegs) > len(patternSegs) {
		params = url.Values{}
		tParams := pathSegs[len(patternSegs):]
		for i := 0; i+1 < len(tParams); i += 2 {
			params.Add(tParams[i], tParams[i+1])
		}
	}
	return entry, controller, action, params, nil
}
