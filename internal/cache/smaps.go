// +----------------------------------------------------------------------
// | darkerjoe [ TheNightGaveMeBlackEyes,ButIUseThemToSearchForLight ]
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Author: darkerjoe <xujoehall@gmail.com> | <gzxuchao@163.com>
// +----------------------------------------------------------------------
// | Description: Smap 基于 sync.Map 的进程内缓存驱动
// +----------------------------------------------------------------------
package cache

import (
	"reflect"
	"sync"
	"time"

	"github.com/darkerjoe/liongo/v8/core"
)

type store struct {
	value  any
	ttl    int
	expire time.Time
}

type Smap struct {
	base
	cache sync.Map

	mu       sync.Mutex          // 保护 keys/index/tagStore/stats
	keys     []string            // 插入顺序(LRU 近似)
	index    map[string]struct{} // key 存在性索引
	maxItems int                 // 容量上限, <=0 表示不限制
	stats    core.CacheStats
}

// 架构函数
// 支持配置: max_items(int)
func NewSmap(config map[string]any) core.Cache {
	ins := &Smap{index: make(map[string]struct{})}
	// 初始化父级
	ins.InitParent()
	if config != nil {
		if val, ok := config["max_items"]; ok {
			if n, ok := toInt(val); ok {
				ins.maxItems = n
			}
		}
	}
	return ins
}

// taggedCache 带标签的缓存视图
// 标签只作用于本视图的 Set, 不再写入共享实例的 tagNames, 避免并发串标签
type taggedCache struct {
	core.Cache
	tags []string
}

func (t *taggedCache) Tag(name string) core.Cache {
	t.tags = append(t.tags, name)
	return t
}

func (t *taggedCache) Tags(names []string) core.Cache {
	t.tags = append(t.tags, names...)
	return t
}

func (t *taggedCache) Set(key string, value any, ttl int) {
	if store, ok := t.Cache.(*Smap); ok {
		store.setWithTags(key, value, ttl, t.tags)
		return
	}
	t.Cache.Set(key, value, ttl)
}

// Tag 标签缓存
func (s *Smap) Tag(name string) core.Cache {
	return &taggedCache{Cache: s, tags: []string{name}}
}

// Tags 多标签缓存
func (s *Smap) Tags(names []string) core.Cache {
	return &taggedCache{Cache: s, tags: append([]string(nil), names...)}
}

// TagClear 清除标签缓存
// 参数值为空时将删除全部标签缓存
func (s *Smap) TagClear(name string) {
	s.mu.Lock()
	var targets []string
	if name == "" {
		for _, vals := range s.tagStore {
			targets = append(targets, vals...)
		}
	} else if vals, ok := s.tagStore[name]; ok {
		targets = append(targets, vals...)
	}
	s.mu.Unlock()

	for _, key := range targets {
		s.cache.Delete(key)
		s.removeKey(key)
	}
}

// Set 写入缓存
func (s *Smap) Set(key string, value any, ttl int) {
	s.setWithTags(key, value, ttl, nil)
}

// setWithTags 写入缓存并登记标签
func (s *Smap) setWithTags(key string, value any, ttl int, tags []string) {
	if ttl < 0 {
		ttl = 0
	}
	expire := buildExpired(ttl)
	s.cache.Store(key, store{value: value, ttl: ttl, expire: expire})

	s.mu.Lock()
	s.trackKeyLocked(key)
	s.evictLocked()
	if len(tags) > 0 {
		s.base.tagRecordWith(key, tags)
	}
	s.mu.Unlock()
}

// Remember 如果不存在则写入缓存
// 如果缓存已存在, 则返回旧值. new 表示是否新写入值
func (s *Smap) Remember(key string, value any, ttl int) (actual any, new bool) {
	rawStoreValue := s.GetRawValue(key)
	if rawStoreValue == nil {
		s.Set(key, value, ttl)
		return value, true
	}
	return rawStoreValue.value, false
}

// Get 读取缓存
// 返回缓存中的值, 如果缓存不存在, 则返回 nil; ok 指示是否找到了缓存
func (s *Smap) Get(key string, def any) (value any, ok bool) {
	rawStoreValue := s.GetRawValue(key)
	if rawStoreValue == nil {
		s.mu.Lock()
		s.stats.Misses++
		s.mu.Unlock()
		return def, false
	}
	s.mu.Lock()
	s.stats.Hits++
	s.mu.Unlock()
	return rawStoreValue.value, true
}

// 自增缓存（针对数值缓存）
func (s *Smap) Inc(key string, step int) (int, bool) {
	rawStoreValue := s.GetRawValue(key)
	if rawStoreValue == nil {
		return 0, false
	}
	current, ok := toInt(rawStoreValue.value)
	if !ok {
		return 0, false
	}
	next := current + step
	if _, exist := s.cache.Swap(key, store{
		value:  next,
		ttl:    rawStoreValue.ttl,
		expire: buildExpired(rawStoreValue.ttl),
	}); !exist {
		return 0, false
	}
	s.TagRecord(key)
	return next, true
}

// 自减缓存（针对数值缓存）
func (s *Smap) Dec(key string, step int) (any, bool) {
	rawStoreValue := s.GetRawValue(key)
	if rawStoreValue == nil {
		return 0, false
	}
	current, ok := toInt(rawStoreValue.value)
	if !ok {
		return 0, false
	}
	next := current - step
	if _, exist := s.cache.Swap(key, store{
		value:  next,
		ttl:    rawStoreValue.ttl,
		expire: buildExpired(rawStoreValue.ttl),
	}); !exist {
		return 0, false
	}
	s.TagRecord(key)
	return next, true
}

// Pull 读取缓存并删除
func (s *Smap) Pull(key string) (any, bool) {
	rawStoreValue := s.GetRawValue(key)
	if rawStoreValue == nil {
		return nil, false
	}
	s.Del(key)
	return rawStoreValue.value, true
}

// Push 追加缓存
// 支持 string 与 slice(元素类型需匹配)
func (s *Smap) Push(key string, value any) bool {
	rawStoreValue := s.GetRawValue(key)
	if rawStoreValue == nil {
		return false
	}
	rv := reflect.ValueOf(rawStoreValue.value)
	switch rv.Kind() {
	case reflect.String:
		str, ok := value.(string)
		if !ok {
			return false
		}
		rawStoreValue.value = rv.String() + str
	case reflect.Slice:
		nv := reflect.ValueOf(value)
		if !nv.IsValid() || !nv.Type().AssignableTo(rv.Type().Elem()) {
			return false
		}
		rawStoreValue.value = reflect.Append(rv, nv).Interface()
	default:
		return false
	}
	// 重置有效期
	rawStoreValue.expire = buildExpired(rawStoreValue.ttl)
	s.cache.Swap(key, *rawStoreValue)
	return true
}

// Del 删除缓存
func (s *Smap) Del(key string) {
	s.cache.Delete(key)
	s.removeKey(key)
}

// Clear 清除所有缓存
func (s *Smap) Clear() {
	s.cache.Clear()
	s.mu.Lock()
	s.tagStore = make(map[string][]string)
	s.keys = nil
	s.index = make(map[string]struct{})
	s.stats.Items = 0
	s.mu.Unlock()
}

// Stats 返回缓存统计
func (s *Smap) Stats() core.CacheStats {
	s.mu.Lock()
	defer s.mu.Unlock()
	stats := s.stats
	stats.Items = len(s.keys)
	return stats
}

// TagRecord 记录标签(加锁版本, 保留给 Inc/Dec/Push 使用)
func (s *Smap) TagRecord(key string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.base.TagRecord(key)
}

// removeKey 从索引/顺序表/标签中移除 key
func (s *Smap) removeKey(key string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.removeKeyLocked(key)
}

// removeKeyLocked 同 removeKey, 调用方必须持有锁
func (s *Smap) removeKeyLocked(key string) {
	if _, ok := s.index[key]; ok {
		delete(s.index, key)
		kept := s.keys[:0]
		for _, item := range s.keys {
			if item != key {
				kept = append(kept, item)
			}
		}
		s.keys = kept
	}
	s.base.removeFromTags(key)
}

// trackKeyLocked 记录 key 插入顺序
func (s *Smap) trackKeyLocked(key string) {
	if _, ok := s.index[key]; ok {
		return
	}
	s.index[key] = struct{}{}
	s.keys = append(s.keys, key)
}

// evictLocked 容量超限时淘汰: 先清过期, 再从最旧开始
func (s *Smap) evictLocked() {
	if s.maxItems <= 0 || len(s.keys) <= s.maxItems {
		return
	}
	// 先清理已过期条目(sync.Map 删除 + 索引/标签同步清理)
	kept := s.keys[:0]
	for _, key := range s.keys {
		if value, ok := s.cache.Load(key); ok {
			entry, valid := value.(store)
			if !valid || checkExpired(entry.expire) {
				s.cache.Delete(key)
				delete(s.index, key)
				s.stats.Evictions++
				continue
			}
		} else {
			// 已被删除的 key 不再保留索引
			delete(s.index, key)
			s.stats.Evictions++
			continue
		}
		kept = append(kept, key)
	}
	s.keys = kept

	for len(s.keys) > s.maxItems {
		oldest := s.keys[0]
		s.keys = s.keys[1:]
		delete(s.index, oldest)
		s.cache.Delete(oldest)
		s.base.removeFromTags(oldest)
		s.stats.Evictions++
	}
}

// 取得存储的原值
func (s *Smap) GetRawValue(key string) *store {
	value, ok := s.cache.Load(key)
	if !ok {
		return nil
	}
	getStoreValue, ok := value.(store)
	if !ok {
		// 删除不合规缓存
		s.cache.Delete(key)
		return nil
	}
	if checkExpired(getStoreValue.expire) {
		// 删除过期缓存, 同时清理索引与标签, 避免长跑内存泄漏
		s.cache.Delete(key)
		s.removeKey(key)
		return nil
	}
	return &getStoreValue
}
