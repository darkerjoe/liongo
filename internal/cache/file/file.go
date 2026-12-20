// +----------------------------------------------------------------------
// | darkerjoe [ TheNightGaveMeBlackEyes,ButIUseThemToSearchForLight ]
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Author: darkerjoe <xujoehall@gmail.com> | <gzxuchao@163.com>
// +----------------------------------------------------------------------
// | Description: 基于 FileSystem 的文件缓存驱动
// +----------------------------------------------------------------------

package file

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"encoding/gob"
	"encoding/hex"
	"fmt"
	"path"
	"reflect"
	"strings"
	"sync"
	"time"

	"github.com/darkerjoe/liongo/v8/core"
)

const magic = "LCF1"

func init() {
	core.RegisterCache("file", New)
	gob.Register("")
	gob.Register(int(0))
	gob.Register(int64(0))
	gob.Register(float64(0))
	gob.Register(false)
	gob.Register([]string{})
	gob.Register(map[string]string{})
	gob.Register(map[string]any{})
	gob.Register([]any{})
	gob.Register(time.Time{})
}

type store struct {
	value  any
	ttl    int
	expire time.Time
}

// File 文件缓存驱动。
type File struct {
	fs     core.FileSystem
	prefix string

	mu       sync.Mutex
	items    map[string]struct{}
	order    []string
	maxItems int
	tags     map[string]map[string]struct{}
	stats    core.CacheStats
}

// New 创建文件缓存；filesystem 由 Runtime 注入。
func New(config map[string]any) (core.Cache, error) {
	fs, _ := config["__filesystem"].(core.FileSystem)
	if fs == nil {
		return nil, fmt.Errorf("cache file: filesystem is required")
	}
	prefix := "cache"
	if raw, ok := config["prefix"].(string); ok && raw != "" {
		prefix = raw
	}
	prefix = path.Clean(strings.Trim(prefix, "/"))
	if prefix == "." || prefix == ".." || strings.HasPrefix(prefix, "../") || strings.Contains(prefix, "\\") {
		return nil, fmt.Errorf("cache file: invalid prefix %q", prefix)
	}
	maxItems := 0
	if value, ok := toInt(config["max_items"]); ok && value > 0 {
		maxItems = value
	}
	return &File{
		fs:       fs,
		prefix:   prefix,
		maxItems: maxItems,
		items:    make(map[string]struct{}),
		tags:     make(map[string]map[string]struct{}),
	}, nil
}

func (f *File) Tag(name string) core.Cache {
	return &taggedCache{Cache: f, tags: []string{name}}
}

func (f *File) Tags(names []string) core.Cache {
	return &taggedCache{Cache: f, tags: append([]string(nil), names...)}
}

func (f *File) TagClear(name string) {
	f.mu.Lock()
	var keys []string
	if name == "" {
		for _, values := range f.tags {
			for key := range values {
				keys = append(keys, key)
			}
		}
	} else if values, ok := f.tags[name]; ok {
		for key := range values {
			keys = append(keys, key)
		}
	}
	f.mu.Unlock()
	for _, key := range keys {
		f.Del(key)
	}
}

func (f *File) Set(key string, value any, ttl int) {
	_ = f.TrySet(key, value, ttl)
}

// TrySet 写入并返回错误；供需要观测缓存失败的调用方使用。
func (f *File) TrySet(key string, value any, ttl int) error {
	return f.setWithTags(key, value, ttl, nil)
}

func (f *File) setWithTags(key string, value any, ttl int, tags []string) error {
	if ttl < 0 {
		ttl = 0
	}
	encoded, err := encodeValue(value, ttl)
	if err != nil {
		return err
	}
	if _, err := f.fs.Put(f.cachePath(key), bytes.NewReader(encoded),
		core.WithOverwrite(),
		core.WithContentType("application/octet-stream"),
	); err != nil {
		return err
	}
	f.mu.Lock()
	f.items[key] = struct{}{}
	f.touchLocked(key)
	for _, tag := range tags {
		if f.tags[tag] == nil {
			f.tags[tag] = make(map[string]struct{})
		}
		f.tags[tag][key] = struct{}{}
	}
	var evicted []string
	if f.maxItems > 0 {
		for len(f.items) > f.maxItems && len(f.order) > 0 {
			victim := f.order[0]
			f.order = f.order[1:]
			delete(f.items, victim)
			for tag, values := range f.tags {
				delete(values, victim)
				if len(values) == 0 {
					delete(f.tags, tag)
				}
			}
			evicted = append(evicted, victim)
		}
	}
	f.stats.Evictions += len(evicted)
	f.mu.Unlock()
	for _, victim := range evicted {
		_ = f.fs.Remove(f.cachePath(victim))
	}
	return nil
}

func (f *File) touchLocked(key string) {
	for i, item := range f.order {
		if item == key {
			f.order = append(f.order[:i], f.order[i+1:]...)
			break
		}
	}
	f.order = append(f.order, key)
}

func (f *File) Remember(key string, value any, ttl int) (actual any, new bool) {
	current, ok := f.getRaw(key)
	if !ok {
		f.Set(key, value, ttl)
		return value, true
	}
	return current.value, false
}

func (f *File) Get(key string, def any) (value any, ok bool) {
	current, ok := f.getRaw(key)
	if !ok {
		f.mu.Lock()
		f.stats.Misses++
		f.mu.Unlock()
		return def, false
	}
	f.mu.Lock()
	f.stats.Hits++
	f.mu.Unlock()
	return current.value, true
}

func (f *File) getRaw(key string) (store, bool) {
	data, err := f.fs.ReadFile(f.cachePath(key))
	if err != nil {
		return store{}, false
	}
	value, ttl, expire, err := decodeValue(data)
	if err != nil {
		_ = f.fs.Remove(f.cachePath(key))
		f.removeItem(key)
		return store{}, false
	}
	if !expire.IsZero() && expire.Before(time.Now()) {
		_ = f.fs.Remove(f.cachePath(key))
		f.removeItem(key)
		f.mu.Lock()
		f.stats.Evictions++
		f.mu.Unlock()
		return store{}, false
	}
	f.mu.Lock()
	f.touchLocked(key)
	f.mu.Unlock()
	return store{value: value, ttl: ttl, expire: expire}, true
}

func (f *File) Inc(key string, step int) (int, bool) {
	current, ok := f.getRaw(key)
	if !ok {
		return 0, false
	}
	value, ok := toInt(current.value)
	if !ok {
		return 0, false
	}
	next := value + step
	f.Set(key, next, current.ttl)
	return next, true
}

func (f *File) Dec(key string, step int) (any, bool) {
	current, ok := f.getRaw(key)
	if !ok {
		return 0, false
	}
	value, ok := toInt(current.value)
	if !ok {
		return 0, false
	}
	next := value - step
	f.Set(key, next, current.ttl)
	return next, true
}

func (f *File) Pull(key string) (any, bool) {
	current, ok := f.getRaw(key)
	if !ok {
		return nil, false
	}
	f.Del(key)
	return current.value, true
}

func (f *File) Push(key string, value any) bool {
	current, ok := f.getRaw(key)
	if !ok {
		return false
	}
	rv := reflect.ValueOf(current.value)
	switch rv.Kind() {
	case reflect.String:
		text, ok := value.(string)
		if !ok {
			return false
		}
		f.Set(key, rv.String()+text, current.ttl)
		return true
	case reflect.Slice:
		item := reflect.ValueOf(value)
		if !item.IsValid() || !item.Type().AssignableTo(rv.Type().Elem()) {
			return false
		}
		next := reflect.Append(rv, item)
		f.Set(key, next.Interface(), current.ttl)
		return true
	default:
		return false
	}
}

func (f *File) Del(key string) {
	_ = f.fs.Remove(f.cachePath(key))
	f.removeItem(key)
}

func (f *File) Clear() {
	_ = f.fs.RemoveAll(f.prefix)
	f.mu.Lock()
	f.items = make(map[string]struct{})
	f.order = nil
	f.tags = make(map[string]map[string]struct{})
	f.stats.Items = 0
	f.mu.Unlock()
}

func (f *File) Stats() core.CacheStats {
	f.mu.Lock()
	defer f.mu.Unlock()
	stats := f.stats
	stats.Items = len(f.items)
	return stats
}

func (f *File) removeItem(key string) {
	f.mu.Lock()
	delete(f.items, key)
	for i, item := range f.order {
		if item == key {
			f.order = append(f.order[:i], f.order[i+1:]...)
			break
		}
	}
	for tag, values := range f.tags {
		delete(values, key)
		if len(values) == 0 {
			delete(f.tags, tag)
		}
	}
	f.mu.Unlock()
}

func (f *File) cachePath(key string) string {
	sum := sha256.Sum256([]byte(key))
	hash := hex.EncodeToString(sum[:])
	return path.Join(f.prefix, hash[:2], hash+".cache")
}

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
	if file, ok := t.Cache.(*File); ok {
		_ = file.setWithTags(key, value, ttl, t.tags)
		return
	}
	t.Cache.Set(key, value, ttl)
}

func encodeValue(value any, ttl int) ([]byte, error) {
	var payload bytes.Buffer
	if err := gob.NewEncoder(&payload).Encode(&value); err != nil {
		return nil, err
	}
	var out bytes.Buffer
	out.WriteString(magic)
	var expire int64
	if ttl > 0 {
		expire = time.Now().Add(time.Duration(ttl) * time.Second).UnixNano()
	}
	_ = binary.Write(&out, binary.BigEndian, int64(ttl))
	_ = binary.Write(&out, binary.BigEndian, expire)
	out.Write(payload.Bytes())
	return out.Bytes(), nil
}

func decodeValue(data []byte) (any, int, time.Time, error) {
	if len(data) < 20 || string(data[:4]) != magic {
		return nil, 0, time.Time{}, fmt.Errorf("cache file: invalid file header")
	}
	ttl := int(binary.BigEndian.Uint64(data[4:12]))
	expireNS := int64(binary.BigEndian.Uint64(data[12:20]))
	var expire time.Time
	if expireNS != 0 {
		expire = time.Unix(0, expireNS)
	}
	var value any
	if err := gob.NewDecoder(bytes.NewReader(data[20:])).Decode(&value); err != nil {
		return nil, 0, time.Time{}, err
	}
	return value, ttl, expire, nil
}

func toInt(value any) (int, bool) {
	switch v := value.(type) {
	case int:
		return v, true
	case int8:
		return int(v), true
	case int16:
		return int(v), true
	case int32:
		return int(v), true
	case int64:
		return int(v), true
	case uint:
		return int(v), true
	case uint8:
		return int(v), true
	case uint16:
		return int(v), true
	case uint32:
		return int(v), true
	case uint64:
		return int(v), true
	case float32:
		return int(v), true
	case float64:
		return int(v), true
	default:
		return 0, false
	}
}

var _ core.Cache = (*File)(nil)
