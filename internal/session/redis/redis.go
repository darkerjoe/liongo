// +----------------------------------------------------------------------
// | darkerjoe [ TheNightGaveMeBlackEyes,ButIUseThemToSearchForLight ]
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Author: darkerjoe <xujoehall@gmail.com> | <gzxuchao@163.com>
// +----------------------------------------------------------------------
// | Description: Redis 有状态 Session 驱动(签名 Cookie + Redis 存储)
// +----------------------------------------------------------------------
package redis

import (
	"context"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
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
	"github.com/darkerjoe/liongo/v8/internal/x/redisx"
)

// config 驱动配置
type config struct {
	Host       string   `json:"host"`
	Port       string   `json:"port"`
	Password   string   `json:"password"`
	DB         int      `json:"db"`
	Prefix     string   `json:"prefix"`
	Timeout    int      `json:"timeout"`
	TTL        int      `json:"ttl"`
	IdleTTL    int      `json:"idle_ttl"`
	CookieName string   `json:"cookie_name"`
	Secure     bool     `json:"secure"`
	HttpOnly   bool     `json:"http_only"`
	SameSite   string   `json:"same_site"`
	Path       string   `json:"path"`
	Domain     string   `json:"domain"`
	Secret     string   `json:"secret"`
	Cluster    bool     `json:"cluster"`
	Addrs      []string `json:"addrs"`
}

// doer 命令执行器: 单机 Client 或集群 Cluster
type doer interface {
	Do(ctx context.Context, args ...any) (any, error)
}

type redisSession struct {
	req    api.Request
	client doer
	cfg    config
	secret string
	key    string
	id     string
	values map[string]any
}

var (
	clientMu sync.Mutex
	clients  = make(map[string]doer)
)

// 默认密钥(未配置 secret 时使用, 重启即失效)
var defaultSecret = func() string {
	buf := make([]byte, 32)
	if _, err := rand.Read(buf); err != nil {
		panic(err)
	}
	return base64.RawURLEncoding.EncodeToString(buf)
}()

// New 架构函数
func New(req api.Request, rawConfig map[string]any) (core.Session, error) {
	if req == nil {
		return nil, errors.New("session.redis: request is nil")
	}
	cfg := config{
		Host:       "127.0.0.1",
		Port:       "6379",
		Prefix:     "liongo:sess:",
		Timeout:    3,
		TTL:        7200,
		IdleTTL:    1800,
		CookieName: "liongo_sid",
		HttpOnly:   true,
		SameSite:   "lax",
		Path:       "/",
	}
	if rawConfig != nil {
		if err := maps.Map2Struct(rawConfig, &cfg); err != nil {
			return nil, fmt.Errorf("session.redis: convert configuration: %w", err)
		}
	}
	if cfg.Port == "" {
		cfg.Port = "6379"
	}
	if cfg.Prefix == "" {
		cfg.Prefix = "liongo:sess:"
	}
	if cfg.Path == "" {
		cfg.Path = "/"
	}
	if cfg.Timeout <= 0 {
		cfg.Timeout = 3
	}
	if cfg.TTL <= 0 {
		cfg.TTL = 7200
	}

	secret := cfg.Secret
	if secret == "" {
		secret = defaultSecret
	}
	client := clientFor(cfg)

	ins := &redisSession{
		req:    req,
		client: client,
		cfg:    cfg,
		secret: secret,
		values: make(map[string]any),
	}

	// 从 Cookie 恢复
	if cookie, err := req.HR().Cookie(cfg.CookieName); err == nil {
		if id, ok := verify(secret, cookie.Value); ok {
			ins.id = id
			ins.key = cfg.Prefix + id
			values, err := ins.load()
			if err != nil {
				return nil, err
			}
			if values != nil {
				ins.values = values
				return ins, nil
			}
		}
	}

	// 新建会话
	ins.id = newId()
	ins.key = cfg.Prefix + ins.id
	return ins, nil
}

// clientFor 按连接参数复用客户端; cluster=true 时使用集群客户端
func clientFor(cfg config) doer {
	var key string
	if cfg.Cluster {
		key = "cluster|" + strings.Join(cfg.Addrs, ",") + "|" + cfg.Password
	} else {
		key = cfg.Host + ":" + cfg.Port + "|" + strconv.Itoa(cfg.DB) + "|" + cfg.Password
	}
	clientMu.Lock()
	defer clientMu.Unlock()
	if client, ok := clients[key]; ok {
		return client
	}
	var client doer
	if cfg.Cluster {
		client = redisx.NewCluster(redisx.ClusterConfig{
			Addrs:    cfg.Addrs,
			Password: cfg.Password,
			DB:       cfg.DB,
			Timeout:  time.Duration(cfg.Timeout) * time.Second,
		})
	} else {
		client = redisx.New(redisx.Config{
			Addr:     cfg.Host + ":" + cfg.Port,
			Password: cfg.Password,
			DB:       cfg.DB,
			Timeout:  time.Duration(cfg.Timeout) * time.Second,
		})
	}
	clients[key] = client
	return client
}

// CloseClients 关闭所有复用的客户端(测试/退出时调用)
func CloseClients() {
	clientMu.Lock()
	list := make([]doer, 0, len(clients))
	for _, client := range clients {
		list = append(list, client)
	}
	clients = make(map[string]doer)
	clientMu.Unlock()
	for _, client := range list {
		if closer, ok := client.(interface{ Close() error }); ok {
			_ = closer.Close()
		}
	}
}

// Id 返回会话 ID
func (s *redisSession) Id() string { return s.id }

// Get 读取会话值
func (s *redisSession) Get(key string) (any, bool) {
	value, ok := s.values[key]
	return value, ok
}

// Set 写入会话值
func (s *redisSession) Set(key string, val any) { s.values[key] = val }

// Del 删除会话值
func (s *redisSession) Del(key string) { delete(s.values, key) }

// Clear 清空会话值
func (s *redisSession) Clear() { s.values = make(map[string]any) }

// Regenerate 重新生成会话 ID, 旧 ID 立即失效
// Regenerate 重新生成会话 ID, 旧 ID 立即失效
// 只下发一次 Set-Cookie, 避免同响应出现新旧两个会话 Cookie
func (s *redisSession) Regenerate() error {
	oldKey := s.key
	s.id = newId()
	s.key = s.cfg.Prefix + s.id
	if err := s.Save(); err != nil {
		return err
	}
	_, _ = s.client.Do(context.Background(), "DEL", oldKey)
	return nil
}

// Save 持久化并下发 Cookie
func (s *redisSession) Save() error {
	payload, err := json.Marshal(map[string]any{"values": s.values})
	if err != nil {
		return err
	}
	seconds := s.cfg.IdleTTL
	if seconds <= 0 {
		seconds = s.cfg.TTL
	}
	ctx, cancel := context.WithTimeout(context.Background(), time.Duration(s.cfg.Timeout)*time.Second)
	defer cancel()
	if _, err := s.client.Do(ctx, "SET", s.key, string(payload), "EX", seconds); err != nil {
		return err
	}
	s.writeCookie()
	return nil
}

// Destroy 销毁会话
func (s *redisSession) Destroy() error {
	ctx, cancel := context.WithTimeout(context.Background(), time.Duration(s.cfg.Timeout)*time.Second)
	defer cancel()
	_, err := s.client.Do(ctx, "DEL", s.key)
	s.values = make(map[string]any)
	s.id = newId()
	s.key = s.cfg.Prefix + s.id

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
	return err
}

// load 从 Redis 读取会话值, 不存在返回 nil,nil
func (s *redisSession) load() (map[string]any, error) {
	ctx, cancel := context.WithTimeout(context.Background(), time.Duration(s.cfg.Timeout)*time.Second)
	defer cancel()
	reply, err := s.client.Do(ctx, "GET", s.key)
	if err != nil {
		if errors.Is(err, redisx.ErrNil) {
			return nil, nil
		}
		return nil, fmt.Errorf("session.redis: load %q: %w", s.key, err)
	}
	text, ok := reply.(string)
	if !ok {
		return nil, fmt.Errorf("session.redis: unexpected reply %T", reply)
	}
	var payload struct {
		Values map[string]any `json:"values"`
	}
	if err := json.Unmarshal([]byte(text), &payload); err != nil {
		return nil, fmt.Errorf("session.redis: decode: %w", err)
	}
	if payload.Values == nil {
		payload.Values = make(map[string]any)
	}
	return payload.Values, nil
}

// writeCookie 下发签名 Cookie
func (s *redisSession) writeCookie() {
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
	if !hmac.Equal([]byte(sign(secret, id)), []byte(value)) {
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

func init() {
	api.RegisterSession("redis", New)
}
