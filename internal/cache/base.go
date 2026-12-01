// +----------------------------------------------------------------------
// | darkerjoe [ TheNightGaveMeBlackEyes,ButIUseThemToSearchForLight ]
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Author: darkerjoe <xujoehall@gmail.com> | <gzxuchao@163.com>
// +----------------------------------------------------------------------
// | Description: DriverParent 缓存驱动实现类父类
// +----------------------------------------------------------------------
package cache

import "slices"

type base struct {
	isTag    bool                // 使用标签标识
	tagNames []string            // 标签名列表
	tagStore map[string][]string // 标签存储
}

// InitParent 初始化父级
func (b *base) InitParent() {
	b.tagStore = make(map[string][]string)
}

// TagRecord 记录标签
// 只循环 TagNames 的值, 如果用户使用了标签(Tag|Tags)定义,
// 会自动加入缓存标签组; 同一个 key 在同一标签下只记录一次
func (b *base) TagRecord(key string) {
	b.tagRecordWith(key, b.tagNames)
	// 清空 TagNames 值(重置)
	b.tagNames = []string{}
}

// tagRecordWith 把 key 记录到指定标签下, 不改动 tagNames
func (b *base) tagRecordWith(key string, names []string) {
	for _, name := range names {
		if slices.Contains(b.tagStore[name], key) {
			continue
		}
		b.tagStore[name] = append(b.tagStore[name], key)
	}
}

// removeFromTags 从所有标签中移除指定 key
// 用于 Del/Clear 时保持标签索引与缓存内容一致
func (b *base) removeFromTags(key string) {
	for name, keys := range b.tagStore {
		kept := keys[:0]
		for _, item := range keys {
			if item != key {
				kept = append(kept, item)
			}
		}
		if len(kept) == 0 {
			delete(b.tagStore, name)
			continue
		}
		b.tagStore[name] = kept
	}
}
