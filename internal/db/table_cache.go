// +----------------------------------------------------------------------
// | darkerjoe [ TheNightGaveMeBlackEyes,ButIUseThemToSearchForLight ]
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Author: darkerjoe <xujoehall@gmail.com> | <gzxuchao@163.com>
// +----------------------------------------------------------------------
// | Description: 表元数据进程级缓存
// +----------------------------------------------------------------------
package db

import (
	"database/sql"
	"sync"
	"time"

	"github.com/darkerjoe/liongo/v8/dbkit"
	"github.com/darkerjoe/liongo/v8/internal/db/internal"
)

type tableCacheItem struct {
	info   internal.TableInfo
	expire time.Time
}

var (
	tableCacheMu  sync.RWMutex
	tableCacheMap = make(map[string]tableCacheItem)
	tableCacheTTL = 5 * time.Minute
)

// tableCacheKey 生成缓存键
func tableCacheKey(schema, table string) string {
	return schema + "." + table
}

// loadCachedTableInfo 读取表元数据, 命中缓存则直接返回
func loadCachedTableInfo(db *sql.DB, schema, table string, dialect dbkit.Dialect) (*internal.TableInfo, error) {
	key := tableCacheKey(schema, table)

	tableCacheMu.RLock()
	item, exist := tableCacheMap[key]
	tableCacheMu.RUnlock()
	if exist && item.expire.After(time.Now()) {
		info := item.info
		return &info, nil
	}

	info := internal.TableInfo{}
	if _, err := info.Initialize(db, schema, table, dialect); err != nil {
		return nil, err
	}

	tableCacheMu.Lock()
	tableCacheMap[key] = tableCacheItem{
		info:   info,
		expire: time.Now().Add(tableCacheTTL),
	}
	tableCacheMu.Unlock()

	return &info, nil
}

// RefreshTable 清除指定表的元数据缓存
// 表结构变更后调用; schema 或 table 为空时清空全部
func RefreshTable(schema, table string) {
	tableCacheMu.Lock()
	defer tableCacheMu.Unlock()
	if schema == "" || table == "" {
		tableCacheMap = make(map[string]tableCacheItem)
		return
	}
	delete(tableCacheMap, tableCacheKey(schema, table))
}

// SetTableCacheTTL 调整缓存有效期(<=0 表示不缓存)
func SetTableCacheTTL(ttl time.Duration) {
	tableCacheMu.Lock()
	defer tableCacheMu.Unlock()
	tableCacheTTL = ttl
}
