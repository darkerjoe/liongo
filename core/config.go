// +----------------------------------------------------------------------
// | darkerjoe [ TheNightGaveMeBlackEyes,ButIUseThemToSearchForLight ]
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Author: darkerjoe <xujoehall@gmail.com> | <gzxuchao@163.com>
// +----------------------------------------------------------------------
// | Description: Config the config center class
// +----------------------------------------------------------------------
package core

import (
	"strings"

	"github.com/darkerjoe/liongo/internal/x/maps"
)

// Config 配置容器
// Deprecated: 框架内部未使用, 保留仅为兼容; 新代码请直接使用 map[string]any 或各驱动的配置结构体
type Config struct {
	opts map[string]any
}

// Set 新增/更新配置
// 如果存在同名 key, 新值会覆盖旧值
//
// 说明: core -> internal/x/maps 是 D-02/NFR-02 的唯一例外；
// internal/x/maps 是仅依赖标准库的叶子工具，不得反向 import core。
func (c *Config) Set(opts map[string]any) {
	var err error
	c.opts, err = maps.DeepMerge(c.opts, opts)
	if err != nil {
		panic(err)
	}
}

// Has 检查配置是否存在
func (c *Config) Has(name string) bool {
	name = strings.ToLower(name)
	// 检查一级配置是否存在
	if _, exists := c.opts[name]; !exists && !strings.Contains(name, ".") {
		return false // 如果没有嵌套配置，直接返回 false
	}
	// 检查嵌套配置
	return c.Get(name, nil) != nil || c.Top(name) != nil
}

// Get 返回配置值, 支持 "." 号取得配置子级
func (c *Config) Get(name string, def any) any {
	// 如果没有提供name，返回整个配置
	if name == "" {
		return c.opts
	}
	// 一级配置名称统一小写
	name = strings.ToLower(name)
	// 如果name不包含点，直接返回一级配置
	if !strings.Contains(name, ".") {
		return c.Top(name)
	}
	// 获取嵌套配置
	parts := strings.Split(name, ".")
	config, exist := c.opts[parts[0]]
	if !exist {
		return def // 如果不存在，返回默认值
	}
	// ----- 分情况处理二级
	// 1. 二级是 map[string]map[string]any 时:
	value, ok := config.(map[string]map[string]any)
	if ok {
		// 返回整个二级key的值
		return value[parts[1]]
	}
	// 2. 二级是 map[string]any 时:
	// 如果二级不是 map[string]any 类型, 则直接返回
	current, ok := config.(map[string]any)
	if !ok {
		return config
	}

	// 遍历嵌套部分
	// 从第二部分开始，因为第一部分已经在config中
	for i, part := range parts[1:] {
		if value, exist := current[part]; exist {
			// 如果是最后一个部分，返回值
			if i == len(parts)-2 {
				return value
			}
			// 否则继续深入嵌套
			if nestedMap, ok := value.(map[string]any); ok {
				current = nestedMap
			} else {
				return def // 如果不是map类型，返回默认值
			}
		} else {
			return def // 如果部分不存在，返回默认值
		}
	}
	return def // 如果没有找到，返回默认值
}

// Top 返回一级配置值
func (c *Config) Top(name string) any {
	// 一级配置名称统一为小写
	name = strings.ToLower(name)
	// 检查一级配置是否存在
	if config, exists := c.opts[name]; exists {
		return config // 如果存在，返回一级配置
	}
	return nil // 如果不存在，返回 nil
}
