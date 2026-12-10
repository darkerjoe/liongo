// +----------------------------------------------------------------------
// | darkerjoe [ TheNightGaveMeBlackEyes,ButIUseThemToSearchForLight ]
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Author: darkerjoe <xujoehall@gmail.com> | <gzxuchao@163.com>
// +----------------------------------------------------------------------
// | Description: cache 路由缓存
// +----------------------------------------------------------------------
package router

import (
	"github.com/darkerjoe/liongo/internal/entry/api"
	"sync"
	"time"
)

type cache struct {
	mutex sync.RWMutex
	store map[string]cacheItem
}
type cacheItem struct {
	expire  time.Time
	handler api.Handler
	params  map[string]string
	pattern string
}

// 架构函数
func NewCache() *cache {
	return &cache{store: make(map[string]cacheItem)}
}

// Get 取得缓存, 当缓存不存在或已过期时, ok 为 false
func (c *cache) Get(key string) (cache cacheItem, ok bool) {
	c.mutex.RLock()
	defer c.mutex.RUnlock()

	if val, exist := c.store[key]; exist {
		if val.expire.After(time.Now()) {
			return val, true
		}
	}
	return cacheItem{}, false
}

// Set 设置缓存, expire 单位为秒
func (c *cache) Set(key string, expire int64, router *Router) {
	c.mutex.Lock()
	defer c.mutex.Unlock()

	duration := time.Duration(expire) * time.Second
	expireTime := time.Now().Add(duration)

	newCache := cacheItem{
		expire:  expireTime,
		params:  router.matchParams,
		handler: router.matchHandler,
		pattern: router.matchPattern,
	}
	c.store[key] = newCache
}

// Del 删除缓存
func (c *cache) Del(key string) {
	c.mutex.Lock()
	defer c.mutex.Unlock()
	delete(c.store, key)
}
