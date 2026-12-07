// +----------------------------------------------------------------------
// | darkerjoe [ TheNightGaveMeBlackEyes,ButIUseThemToSearchForLight ]
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Author: darkerjoe <xujoehall@gmail.com> | <gzxuchao@163.com>
// +----------------------------------------------------------------------
// | Description: Cache 缓存接口
// +----------------------------------------------------------------------
package core

import "fmt"

// CacheStats 缓存统计
type CacheStats struct {
	Items     int // 当前条目数
	Hits      int // 命中次数
	Misses    int // 未命中次数
	Evictions int // 淘汰次数
}

// CacheFactory 接口
type Cache interface {
	// Tag 标签缓存
	Tag(name string) Cache
	// Tags 多标签缓存
	Tags(names []string) Cache
	// TagClear 清除标签缓存
	// 参数值为空时将删除全部标签缓存
	TagClear(name string)
	// Set 写入缓存
	Set(key string, value any, ttl int)
	// Remember 如果不存在则写入缓存
	// 如果缓存已存在, 则返回旧值. new 表示是否新写入值
	Remember(key string, value any, ttl int) (actual any, new bool)
	// Get 读取缓存
	// 返回缓存中的值, 如果缓存不存在, 则返回 nil; ok 指示是否找到了缓存
	Get(key string, def any) (value any, ok bool)
	// Inc 自增缓存（针对数值缓存）
	// 返回自增步长后的值, 如果错误则 bool 为 false
	Inc(key string, step int) (int, bool)
	// Dec 自减缓存（针对数值缓存）
	// 返回自减步长后的值, 如果错误则 bool 为 false
	Dec(key string, step int) (any, bool)
	// Pull 读取缓存并删除
	Pull(key string) (any, bool)
	// Push 追加缓存
	// 此方法仅限于 slice|string 类型
	Push(key string, value any) bool
	// Del 删除缓存
	Del(key string)
	// Clear 清除所有缓存
	Clear()
	// Stats 返回缓存统计
	Stats() CacheStats
}

// ----- 注册缓存组件
// CacheFactory 工厂函数类型：接收配置，返回组件实例
type CacheFactory func(config map[string]any) (Cache, error)

// CacheWithError 可选：可观测写入错误的缓存驱动。
type CacheWithError interface {
	TrySet(key string, value any, ttl int) error
}

// cacheStore 组件注册存储
var cacheStore = make(map[string]CacheFactory)

// RegisterCache 注册组件
func RegisterCache(name string, factory CacheFactory) {
	if _, exists := cacheStore[name]; exists {
		panic(fmt.Sprintf("the Cache component %s already registered", name))
	}
	cacheStore[name] = factory
}

// NewCache 选择组件并返回实例化对象
func NewCache(name string, config map[string]any) (Cache, error) {
	if fn, ok := cacheStore[name]; ok {
		return fn(config)
	}
	return nil, fmt.Errorf("the Cache component %s not found", name)
}
