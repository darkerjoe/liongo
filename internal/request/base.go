// +----------------------------------------------------------------------
// | darkerjoe [ TheNightGaveMeBlackEyes,ButIUseThemToSearchForLight ]
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Author: darkerjoe <xujoehall@gmail.com> | <gzxuchao@163.com>
// +----------------------------------------------------------------------
// | Description: base 请求组件模式基础类
// +----------------------------------------------------------------------
package request

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"net"
	"net/http"
	"net/url"
	"path/filepath"
	"strings"
	"time"

	"github.com/darkerjoe/liongo/v8/internal/x/netx"
)

// MaxBodySize 请求体大小上限(字节), <=0 表示不限制
// 作为未注入 App 级限制时的默认值。
var MaxBodySize int64 = 1 << 20

// SetMaxBodySize 设置默认请求体大小上限。
func SetMaxBodySize(size int64) {
	MaxBodySize = size
}

type bodyLimitKey struct{}

// WithMaxBodySize 为单个请求注入 App 级请求体上限。
func WithMaxBodySize(r *http.Request, size int64) *http.Request {
	if r == nil || size <= 0 {
		return r
	}
	return r.WithContext(context.WithValue(r.Context(), bodyLimitKey{}, size))
}

func maxBodySize(r *http.Request) int64 {
	if r != nil {
		if value, ok := r.Context().Value(bodyLimitKey{}).(int64); ok {
			return value
		}
	}
	return MaxBodySize
}

type base struct {
	hr        *http.Request
	rw        http.ResponseWriter
	ctx       context.Context
	lawUrl    *url.URL // http *url.URL 实例
	lawUrlStr string   // http *url.URL 字符串值

	method        string              // 请求方法, eg.GET|POST|PUT...
	protocol      string              // 通信协议, eg.HTTP/1.1
	header        map[string][]string // HTTP头信息
	cookie        []http.Cookie       // HTTP Cookie 信息
	contentLength int64               // 请求内容长度
	host          string              // HOST, eg.> www.demo.com:8080
	clientIp      string              // 请求客户端IP
	scheme        string              // 访问协议, eg.> http|https|cli...
	// Username 和 Passwrod 传递格式: Scheme://username:password@host/path
	username string // 认证用户名称
	password string // 认证用户密码
	// Username 和 Passwrod 传递格式: Scheme://username:password@host/path
	port string // 访问端口, eg.> 80|8080...
	// 无论哪种传参模式, 最终都处理成这个值
	path         string                // path, eg.> /api/Todo/Index/id/12/name/joe/ml/zh-CN.html
	fragment     string                // URL片段, eg.> fragment, 即不包含"#"号的 fragment
	params       map[string]string     // 路由段参数, 由路由器匹配后回填
	bodyTooLarge bool                  // 请求体是否超过 MaxBodySize
	rootDomain   string                // 根域名
	subDomain    string                // 子域名
	panDomain    string                // 泛域名
	urlSuffix    string                // 请求地址静态后缀, eg.html|json|xml...
	entry        string                // 入口名称
	controller   string                // 控制器名称
	action       string                // 控制器方法名称
	rawParames   map[string]url.Values // 原始请求参数集合, 包含所有的请求类型参数
	lawParames   map[string]any        // 合并后的参数
}

// Init 初始化属性值
func (b *base) initialize(r *http.Request, w http.ResponseWriter) {
	b.hr = r
	b.rw = w
	b.ctx = r.Context()
	b.lawUrl = r.URL
	b.lawUrlStr = r.URL.String()
	b.method = r.Method
	b.protocol = r.Proto
	b.header = make(map[string][]string)
	b.header = r.Header
	b.contentLength = r.ContentLength
	b.host = r.Host
	// dp.ClientIp = r.RemoteAddr  // @todo: 需要方法取得真实客户端IP地址, 如代理等各种情形
	b.clientIp = netx.FuncParseClientIp(r)
	if netIp := net.ParseIP(b.clientIp); netIp == nil {
		b.clientIp = "0.0.0.0"
	}
	b.username = r.URL.User.Username()
	if passwd, ok := r.URL.User.Password(); ok {
		b.password = passwd
	}
	b.scheme = r.URL.Scheme
	b.port = r.URL.Port()
	b.path = r.URL.Path
	b.fragment = r.URL.Fragment
	// 设置 domain
	domainResult := netx.FuncParseDomain(b.Host(false))
	b.rootDomain = domainResult.RootDomain
	b.subDomain = domainResult.FirstLabel
	b.panDomain = domainResult.Prefix
	// 设置 UrlSuffix
	if ext := filepath.Ext(b.path); ext != "" {
		b.urlSuffix = strings.ToLower(strings.TrimLeft(ext, "."))
	}
	// 初始化参数字段
	b.rawParames = make(map[string]url.Values)
	b.lawParames = make(map[string]any)
	b.params = make(map[string]string)
	// 解析 URL.Path: /<entry>/<controller>/<action>
	b.parsePath("<entry>/<controller>/<action>", b.path)
}

// parsePath 解析 URL.Path 到入口/控制器/方法三个字段
func (b *base) parsePath(pattern, path string) {
	entry, controller, action, _, err := netx.ParseUrlPattern(pattern, path)
	if err != nil {
		// 路径不足三段或静态段不匹配时保持为空, 不影响请求继续处理
		return
	}
	b.entry = entry
	b.controller = controller
	b.action = action
}

// HR 返回 *http.Request 实例
func (b *base) HR() *http.Request { return b.hr }

// RW 返回 http.ResponseWriters 实例
func (b *base) RW() http.ResponseWriter { return b.rw }

// Ctx 返回 http.Request context.Context 实例
func (b *base) Ctx() context.Context { return b.ctx }

// LawUrl 返回 http *url.URL 实例
func (b *base) LawUrl() *url.URL { return b.lawUrl }

// LawUrlStr 返回 http *url.URL 字符串值
func (b *base) LawUrlStr() string { return b.lawUrlStr }

// Method 返回请求方法, eg.GET|POST|PUT...
func (b *base) Method() string { return b.method }

// Protocol 返回通信协议, eg.HTTP/1.1
func (b *base) Protocol() string { return b.protocol }

// Header 返回HTTP头信息
func (b *base) Header() map[string][]string { return b.header }

// Cookie 返回HTTP Cookie 信息
func (b *base) Cookie() []http.Cookie { return b.cookie }

// ContentLength 返回请求内容长度
func (b *base) ContentLength() int64 { return b.contentLength }

// MimeType 返回当前请求的资源类型
// 返回值一律小写, eg.json|
func (b *base) MimeType() string {
	// 1. 从 UrlSuffix 中取值
	if urlsuffix := b.UrlSuffix(); urlsuffix != "" {
		return strings.ToLower(urlsuffix)
	}
	// 2. 从 Accept 头中取值(忽略 ;q= 等参数)
	accept := b.HR().Header.Get("Accept")
	if accept == "" {
		return ""
	}
	rawAcceptVal, _, _ := strings.Cut(accept, ";")
	rawAcceptVal = strings.TrimSpace(rawAcceptVal)
	if rawAcceptVal == "" {
		return ""
	}
	for item := range strings.SplitSeq(rawAcceptVal, ",") {
		item = strings.TrimSpace(item)
		for key, val := range netx.VarMimeType {
			for v := range strings.SplitSeq(val, ",") {
				if strings.TrimSpace(v) == item {
					return strings.ToLower(key)
				}
			}
		}
	}
	return ""
}

// Lang 返回用户语言
func (b *base) Lang() string {
	return netx.ExtractLang(b.hr, "ml", "ml")
}

// Host 返回HOST, eg.> www.demo.com:8080
func (b *base) Host(isport bool) string {
	if isport == false {
		// 去除端口
		if idx := strings.LastIndex(b.host, ":"); idx != -1 {
			// 注意: IPv6 地址包含多个 ":"，但 IPv6 用方括号包围，这里简单处理
			// 若 raw 含有 "["，则认为是 IPv6，跳过
			if !strings.Contains(b.host, "[") {
				return b.host[:idx]
			}
		}
	}

	return b.host
}

// ClientIp 返回请求客户端IP
func (b *base) ClientIp() string { return b.clientIp }

// Scheme 返回访问协议, eg.> http|https|cli...
func (b *base) Scheme() string { return b.scheme }

// Username 返回认证用户名称
func (b *base) Username() string { return b.username }

// Password 返回认证用户密码
func (b *base) Password() string { return b.password }

// Port 返回访问端口, eg.> 80|8080...
func (b *base) Port() string { return b.port }

// Path 返回path, eg.> /api/Todo/Index/id/12/name/joe/ml/zh-CN.html
func (b *base) Path() string { return b.path }

// Fragment 返回URL片段, eg.> fragment, 即不包含"#"号的 fragment
func (b *base) Fragment() string { return b.fragment }

// RootDomain 返回根域名
func (b *base) RootDomain() string { return b.rootDomain }

// SubDomain 返回子域名
func (b *base) SubDomain() string { return b.subDomain }

// PanDomain 返回泛域名
func (b *base) PanDomain() string { return b.panDomain }

// UrlSuffix 返回请求地址静态后缀, eg.html|json|xml...
func (b *base) UrlSuffix() string { return b.urlSuffix }

// RawParames 返回原始请求参数集合, 包含所有的请求类型参数
func (b *base) RawParames() map[string]url.Values { return b.rawParames }

// LawParams 返回合并后的参数
func (b *base) LawParams() map[string]any { return b.lawParames }

// Param 返回路由段参数
func (b *base) Param(name string) (string, bool) {
	val, ok := b.params[name]
	return val, ok
}

// Params 返回全部路由段参数
func (b *base) Params() map[string]string { return b.params }

// SetParams 由路由器在匹配成功后回填路由参数, 同时并入 LawParams
func (b *base) SetParams(params map[string]string) {
	if b.params == nil {
		b.params = make(map[string]string)
	}
	for key, val := range params {
		b.params[key] = val
		b.lawParames[key] = val
	}
}

// EntryName 返回请求的入口名称
func (b *base) EntryName() string { return b.entry }

// ControllerName 返回请求的控制器名称
func (b *base) ControllerName() string { return b.controller }

// ActionName 返回请求的控制器方法名称
func (b *base) ActionName() string { return b.action }

// IsAjax 返回是否 ajax 请求
func (b *base) IsAjax() bool {
	return b.HR().Header.Get("X-Requested-With") == "XMLHttpRequest"
}

// IsPjax 返回是否 pjax 请求
func (b *base) IsPjax() bool {
	return b.HR().Header.Get("X-PJAX") == "true"
}

// IsJson 返回是否 json 请求
func (b *base) IsJson() bool {
	if b.MimeType() == "json" {
		return true
	}
	return false
}

// RequestTime 取得当前请求的时间
func (b *base) RequestTime() time.Time { return time.Now() }

// InitRawQuery 初始化参数解析器
func (b *base) InitRawQuery() {
	// 1. URL Query 参数
	b.rawParames["query"] = b.hr.URL.Query()
	// 2. 根据 Content-Type 解析 Body(忽略 charset 等后缀)
	ct := b.hr.Header.Get("Content-Type")
	if before, _, ok := strings.Cut(ct, ";"); ok {
		ct = before
	}
	ct = strings.ToLower(strings.TrimSpace(ct))
	switch ct {
	case "application/x-www-form-urlencoded":
		b.markBodyError(b.parseFormParams())
	case "application/json":
		b.markBodyError(b.parseJSONParams())
	case "multipart/form-data":
		b.markBodyError(b.parseMultipleFormParams())
	}
	// 3. 合并所有参数到 LawParames(后写覆盖前写)
	for _, pipe := range []string{"query", "form", "body", "file"} {
		for key, values := range b.rawParames[pipe] {
			b.lawParames[key] = values
		}
	}
}

// markBodyError 记录请求体解析错误, 并识别超限
func (b *base) markBodyError(err error) {
	if err == nil {
		return
	}
	var tooLarge *http.MaxBytesError
	if errors.As(err, &tooLarge) {
		b.bodyTooLarge = true
	}
}

// BodyTooLarge 报告请求体是否超过 MaxBodySize 上限
func (b *base) BodyTooLarge() bool { return b.bodyTooLarge }

// parseFormParams 解析表单参数
func (b *base) parseFormParams() error {
	if err := b.hr.ParseForm(); err != nil {
		return err
	}
	b.rawParames["form"] = b.hr.PostForm
	return nil
}

// parseJSONParams 解析JSON Body
func (b *base) parseJSONParams() error {
	defer b.hr.Body.Close()
	var jsonParams map[string]any
	decoder := json.NewDecoder(b.hr.Body)
	if err := decoder.Decode(&jsonParams); err != nil {
		return err
	}
	var extra any
	if err := decoder.Decode(&extra); err != io.EOF {
		if err == nil {
			return errors.New("request: multiple JSON values")
		}
		return err
	}
	values := make(url.Values, len(jsonParams))
	for key, val := range jsonParams {
		switch item := val.(type) {
		case nil:
			values[key] = []string{""}
		case string:
			values[key] = []string{item}
		default:
			encoded, err := json.Marshal(item)
			if err != nil {
				continue
			}
			values[key] = []string{string(encoded)}
		}
	}
	b.rawParames["body"] = values
	return nil
}

// parseMultipleFormParams 解析Multipart表单（包含文件上传）
func (b *base) parseMultipleFormParams() error {
	// 最大支持32M大小文件上传
	if err := b.hr.ParseMultipartForm(32 << 20); err != nil {
		return err
	}
	if b.hr.MultipartForm != nil {
		b.rawParames["file"] = b.hr.MultipartForm.Value
	}
	return nil
}

// MulBody 多次读取请求体：会完整读入内存。
// Deprecated: JSON 参数解析已改用流式 decoder；不要在新代码中使用。
func (b *base) MulBody() ([]byte, error) {
	if b.hr.GetBody == nil {
		return io.ReadAll(b.hr.Body) // 创建GetBody函数（仅对某些请求类型可用）
	}
	body, err := io.ReadAll(b.hr.Body)
	if err != nil {
		return nil, err
	}
	// 重置body
	b.hr.Body = io.NopCloser(bytes.NewReader(body))
	return body, nil
}
