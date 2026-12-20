// +----------------------------------------------------------------------
// | darkerjoe [ TheNightGaveMeBlackEyes,ButIUseThemToSearchForLight ]
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Author: darkerjoe <xujoehall@gmail.com> | <gzxuchao@163.com>
// +----------------------------------------------------------------------
// | Description: Memory 有状态 Session 驱动(签名 Cookie + 进程内存储)
// +----------------------------------------------------------------------
package memory

import (
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"errors"
	"fmt"
	"github.com/darkerjoe/liongo/v8/internal/entry/api"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/darkerjoe/liongo/v8/core"
	"github.com/darkerjoe/liongo/v8/internal/x/maps"
)

// config 驱动配置
type config struct {
	CookieName string `json:"cookie_name"`
	TTL        int    `json:"ttl"`      // 绝对过期(秒)
	IdleTTL    int    `json:"idle_ttl"` // 空闲过期(秒)
	Secure     bool   `json:"secure"`
	HttpOnly   bool   `json:"http_only"`
	SameSite   string `json:"same_site"` // lax|strict|none
	Path       string `json:"path"`
	Domain     string `json:"domain"`
	Secret     string `json:"secret"`
}

// sessionData 服务端会话数据
type sessionData struct {
	values map[string]any
	expire time.Time
}

// Store 进程内会话存储
type Store struct {
	mu     sync.RWMutex
	items  map[string]sessionData
	lastGC time.Time
}

// gcInterval 过期会话清理间隔
const gcInterval = time.Minute

// NewStore 创建存储
func NewStore() *Store {
	return &Store{items: make(map[string]sessionData)}
}

var defaultStore = NewStore()

// defaultSecret 进程级随机密钥(未配置 secret 时使用, 重启即失效)
var defaultSecret = func() string {
	buf := make([]byte, 32)
	if _, err := rand.Read(buf); err != nil {
		panic(err)
	}
	return base64.RawURLEncoding.EncodeToString(buf)
}()

type memorySession struct {
	req    api.Request
	store  *Store
	cfg    config
	secret string
	id     string
	values map[string]any
	isNew  bool
}

// New 架构函数
func New(req api.Request, rawConfig map[string]any) (core.Session, error) {
	if req == nil {
		return nil, errors.New("session.memory: request is nil")
	}
	cfg := config{
		CookieName: "liongo_sid",
		TTL:        7200,
		IdleTTL:    1800,
		HttpOnly:   true,
		SameSite:   "lax",
		Path:       "/",
	}
	if rawConfig != nil {
		if err := maps.Map2Struct(rawConfig, &cfg); err != nil {
			return nil, fmt.Errorf("session.memory: convert configuration: %w", err)
		}
	}
	if cfg.TTL <= 0 {
		cfg.TTL = 7200
	}
	if cfg.Path == "" {
		cfg.Path = "/"
	}
	secret := cfg.Secret
	if secret == "" {
		secret = defaultSecret
	}

	ins := &memorySession{
		req:    req,
		store:  defaultStore,
		cfg:    cfg,
		secret: secret,
		values: make(map[string]any),
	}

	// 尝试从 Cookie 恢复
	if cookie, err := req.HR().Cookie(cfg.CookieName); err == nil {
		if sid, ok := verify(secret, cookie.Value); ok {
			if data, exist := ins.store.load(sid); exist {
				ins.id = sid
				// 复制一份, 避免并发请求共享同一个 map(concurrent map writes)
				ins.values = cloneValues(data.values)
				return ins, nil
			}
		}
	}
	// 新建
	ins.id = newId()
	ins.isNew = true
	return ins, nil
}

// Id 返回会话 ID
func (s *memorySession) Id() string { return s.id }

// Get 读取会话值
func (s *memorySession) Get(key string) (any, bool) {
	val, ok := s.values[key]
	return val, ok
}

// Set 写入会话值
func (s *memorySession) Set(key string, val any) { s.values[key] = val }

// Del 删除会话值
func (s *memorySession) Del(key string) { delete(s.values, key) }

// Clear 清空会话值
func (s *memorySession) Clear() { s.values = make(map[string]any) }

// Regenerate 重新生成会话 ID, 旧 ID 立即失效
func (s *memorySession) Regenerate() error {
	oldId := s.id
	s.id = newId()
	s.store.save(s.id, s.values, s.expireAt())
	s.store.delete(oldId)
	s.isNew = false
	return s.writeCookie()
}

// Save 持久化并下发 Cookie
func (s *memorySession) Save() error {
	s.store.save(s.id, s.values, s.expireAt())
	s.isNew = false
	return s.writeCookie()
}

// Destroy 销毁会话
func (s *memorySession) Destroy() error {
	s.store.delete(s.id)
	s.values = make(map[string]any)
	s.id = newId()
	http.SetCookie(s.req.RW(), &http.Cookie{
		Name:     s.cfg.CookieName,
		Value:    "",
		Path:     s.cfg.Path,
		Domain:   s.cfg.Domain,
		MaxAge:   -1,
		Expires:  time.Now().Add(-time.Hour),
		HttpOnly: s.cfg.HttpOnly,
		Secure:   s.cfg.Secure,
	})
	return nil
}

// expireAt 计算过期时间: 空闲过期优先
func (s *memorySession) expireAt() time.Time {
	seconds := s.cfg.IdleTTL
	if seconds <= 0 {
		seconds = s.cfg.TTL
	}
	return time.Now().Add(time.Duration(seconds) * time.Second)
}

// writeCookie 下发签名 Cookie
func (s *memorySession) writeCookie() error {
	http.SetCookie(s.req.RW(), &http.Cookie{
		Name:     s.cfg.CookieName,
		Value:    sign(s.secret, s.id),
		Path:     s.cfg.Path,
		Domain:   s.cfg.Domain,
		MaxAge:   s.cfg.TTL,
		Secure:   s.cfg.Secure,
		HttpOnly: s.cfg.HttpOnly,
		SameSite: parseSameSite(s.cfg.SameSite),
	})
	return nil
}

// load 读取未过期会话
func (st *Store) load(id string) (sessionData, bool) {
	st.mu.RLock()
	data, exist := st.items[id]
	st.mu.RUnlock()
	if !exist {
		return sessionData{}, false
	}
	if !data.expire.IsZero() && time.Now().After(data.expire) {
		st.delete(id)
		return sessionData{}, false
	}
	return sessionData{values: cloneValues(data.values), expire: data.expire}, true
}

// save 写入会话
// 存储层保存副本, 避免与请求对象共享 map
func (st *Store) save(id string, values map[string]any, expire time.Time) {
	now := time.Now()
	st.mu.Lock()
	defer st.mu.Unlock()
	st.items[id] = sessionData{values: cloneValues(values), expire: expire}
	if now.Sub(st.lastGC) >= gcInterval {
		st.gcLocked(now)
	}
}

// gcLocked 清理过期会话, 调用方必须持有写锁
func (st *Store) gcLocked(now time.Time) int {
	removed := 0
	for id, item := range st.items {
		if !item.expire.IsZero() && now.After(item.expire) {
			delete(st.items, id)
			removed++
		}
	}
	st.lastGC = now
	return removed
}

// GC 主动清理过期会话, 返回清理数量
func (st *Store) GC() int {
	st.mu.Lock()
	defer st.mu.Unlock()
	return st.gcLocked(time.Now())
}

// delete 删除会话
func (st *Store) delete(id string) {
	st.mu.Lock()
	defer st.mu.Unlock()
	delete(st.items, id)
}

// Count 返回当前会话数(测试/运维用)
func (st *Store) Count() int {
	st.mu.RLock()
	defer st.mu.RUnlock()
	return len(st.items)
}

// cloneValues 复制会话值 map
func cloneValues(values map[string]any) map[string]any {
	cloned := make(map[string]any, len(values))
	for key, val := range values {
		cloned[key] = val
	}
	return cloned
}

// newId 生成 32 字节随机 ID
func newId() string {
	buf := make([]byte, 32)
	if _, err := rand.Read(buf); err != nil {
		panic(err)
	}
	return base64.RawURLEncoding.EncodeToString(buf)
}

// sign 生成 "id.mac"
func sign(secret, id string) string {
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write([]byte(id))
	return id + "." + base64.RawURLEncoding.EncodeToString(mac.Sum(nil))
}

// verify 校验签名并返回 id
func verify(secret, value string) (string, bool) {
	idx := strings.LastIndex(value, ".")
	if idx <= 0 || idx == len(value)-1 {
		return "", false
	}
	id := value[:idx]
	expected := sign(secret, id)
	if !hmac.Equal([]byte(expected), []byte(value)) {
		return "", false
	}
	return id, true
}

// parseSameSite 解析 SameSite
func parseSameSite(value string) http.SameSite {
	switch strings.ToLower(value) {
	case "strict":
		return http.SameSiteStrictMode
	case "none":
		return http.SameSiteNoneMode
	case "lax":
		return http.SameSiteLaxMode
	}
	return http.SameSiteDefaultMode
}

// String 调试用
func (s *memorySession) String() string {
	return "session(" + s.id + "," + strconv.Itoa(len(s.values)) + ")"
}

func init() {
	api.RegisterSession("memory", New)
}
