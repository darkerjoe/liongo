// +----------------------------------------------------------------------
// | darkerjoe [ TheNightGaveMeBlackEyes,ButIUseThemToSearchForLight ]
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Author: darkerjoe <xujoehall@gmail.com> | <gzxuchao@163.com>
// +----------------------------------------------------------------------
// | Description: Http HTTP.Cookie 驱动实现类
// +----------------------------------------------------------------------
package cookie

import (
	"net/http"
	"sync"
	"time"
)

type Http struct {
	mu      sync.RWMutex
	cookies map[string]*http.Cookie
}

// 架构函数
func NewHttp(config map[string]any) *Http {
	ins := &Http{
		cookies: make(map[string]*http.Cookie),
	}
	return ins
}

// Get 返回指定 cookie 值
func (h *Http) Get(name string) *http.Cookie {
	h.mu.RLock()
	defer h.mu.RUnlock()
	if cookie, exist := h.cookies[name]; exist {
		return cookie
	}
	return nil
}

// Set 设置/添加 cookie
func (h *Http) Set(cookie *http.Cookie) {
	if cookie == nil {
		return
	}
	h.mu.Lock()
	defer h.mu.Unlock()
	h.cookies[cookie.Name] = cookie
}

// Has 检查是否存在 cookie
func (h *Http) Has(name string) bool {
	h.mu.RLock()
	defer h.mu.RUnlock()
	_, exist := h.cookies[name]
	return exist
}

// Del 删除Cookie
// 如果 cookie 不存在则返回 false
func (h *Http) Del(name string) bool {
	h.mu.Lock()
	defer h.mu.Unlock()
	if cookie, exist := h.cookies[name]; exist {
		duration, _ := time.ParseDuration("-1s")
		cookie.Expires = time.Now().Add(duration)
		cookie.MaxAge = 0
		h.cookies[name] = cookie
		return true
	}
	return false
}

// Save 最终写入 cookie 到 http.ResponseWriter
// 写完后清空内部 map, 避免同一实例重复下发
func (h *Http) Save(w http.ResponseWriter) {
	h.mu.Lock()
	cookies := make([]*http.Cookie, 0, len(h.cookies))
	for _, cookie := range h.cookies {
		cookies = append(cookies, cookie)
	}
	h.cookies = make(map[string]*http.Cookie)
	h.mu.Unlock()

	for _, cookie := range cookies {
		http.SetCookie(w, cookie)
	}
}
