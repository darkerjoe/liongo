// +----------------------------------------------------------------------
// | darkerjoe [ TheNightGaveMeBlackEyes,ButIUseThemToSearchForLight ]
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Author: darkerjoe <xujoehall@gmail.com> | <gzxuchao@163.com>
// +----------------------------------------------------------------------
// | Description: 请求组件定义文件
// +----------------------------------------------------------------------
package core

import (
	"context"
	"fmt"
	"net/http"
	"net/url"
	"time"
)

// Request 请求组件接口。
//
// Deprecated: HTTP 专用适配器；v0.14 起不应进入通用 Entry/Dispatcher 链路，
// 新代码使用 Invocation/Reply。计划在 v1.0 物理移除或迁移到 HTTP 专用包。
type Request interface {
	// HR 返回 *http.Request 实例
	HR() *http.Request
	// RW 返回 http.ResponseWriters 实例
	RW() http.ResponseWriter
	// Ctx 返回 http.Request context.Context 实例
	Ctx() context.Context
	// LawUrl 返回 http *url.URL 实例
	LawUrl() *url.URL
	// LawUrlStr 返回 http *url.URL 字符串值
	LawUrlStr() string
	// Method 返回请求方法, eg.GET|POST|PUT...
	Method() string
	// Protocol 返回通信协议, eg.HTTP/1.1
	Protocol() string
	// Header 返回HTTP头信息
	Header() map[string][]string
	// Cookie 返回HTTP Cookie 信息
	Cookie() []http.Cookie
	// ContentLength 返回请求内容长度
	ContentLength() int64
	// MimeType 返回当前请求的资源类型
	// 注: 此方法无对应结构字段
	MimeType() string
	// Lang 返回用户语言
	// 注: 此方法无对应结构字段
	Lang() string
	// Host 返回HOST, eg.> www.demo.com:8080
	Host(isport bool) string
	// ClientIp 返回请求客户端IP
	ClientIp() string
	// Scheme 返回访问协议, eg.> http|https|cli...
	Scheme() string
	// Username 返回认证用户名称
	Username() string
	// Password 返回认证用户密码
	Password() string
	// Port 返回访问端口, eg.> 80|8080...
	Port() string
	// Path 返回path, eg.> /api/Todo/Index/id/12/name/joe/ml/zh-CN.html
	Path() string
	// Fragment 返回URL片段, eg.> fragment, 即不包含"#"号的 fragment
	Fragment() string
	// RootDomain 返回根域名
	RootDomain() string
	// SubDomain 返回子域名
	SubDomain() string
	// PanDomain 返回泛域名
	PanDomain() string
	// UrlSuffix 返回请求地址静态后缀, 不包含"."号, eg.html|json|xml...
	UrlSuffix() string
	// RawParames 返回原始请求参数集合, 包含所有的请求类型参数
	RawParames() map[string]url.Values
	// LawParams 返回合并后的参数
	LawParams() map[string]any
	// InitRawQuery 初始化请求参数解析(query/form/body/file)
	InitRawQuery()
	// BodyTooLarge 报告请求体是否超过 MaxBodySize 上限
	BodyTooLarge() bool
	// Param 返回路由段参数
	Param(name string) (string, bool)
	// Params 返回全部路由段参数
	Params() map[string]string
	// SetParams 由路由器在匹配成功后回填路由参数
	SetParams(params map[string]string)
	// EntryName 返回请求的入口名称
	EntryName() string
	// ControllerName 返回请求的控制器名称
	ControllerName() string
	// ActionName 返回请求的控制器方法名称
	ActionName() string
	// IsAjax 返回是否 ajax 请求
	IsAjax() bool
	// IsPjax 返回是否 pjax 请求
	IsPjax() bool
	// IsJson 返回是否 json 请求
	IsJson() bool
	// RequestTime 取得当前请求的时间
	RequestTime() time.Time
}

// ----- 注册请求组件
// RequestFactory 工厂函数类型：接收配置，返回组件实例
type RequestFactory func(r *http.Request, w http.ResponseWriter) (Request, error)

// requestStore 请求组件注册存储
var requestStore = make(map[string]RequestFactory)

// RegisterRequest 注册请求组件
func RegisterRequest(name string, factory RequestFactory) {
	if _, exists := requestStore[name]; exists {
		panic(fmt.Sprintf("the Request component %s already registered", name))
	}
	requestStore[name] = factory
}

// NewRequest 选择请求组件并返回实例化对象
func NewRequest(name string, r *http.Request, w http.ResponseWriter) (Request, error) {
	if fn, ok := requestStore[name]; ok {
		return fn(r, w)
	}
	return nil, fmt.Errorf("the Request component %s not found", name)
}
