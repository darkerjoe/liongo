// +----------------------------------------------------------------------
// | darkerjoe [ TheNightGaveMeBlackEyes,ButIUseThemToSearchForLight ]
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Author: darkerjoe <xujoehall@gmail.com> | <gzxuchao@163.com>
// +----------------------------------------------------------------------
// | Description: 应用装配层: 中间件链 / recover / 访问日志 / 优雅退出
// +----------------------------------------------------------------------
package liongo

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"github.com/darkerjoe/liongo/internal/entry/api"
	"log/slog"
	"net/http"
	"runtime/debug"
	"strconv"
	"sync/atomic"
	"time"

	"github.com/darkerjoe/liongo/core"
	entrycli "github.com/darkerjoe/liongo/internal/entry/cli"
	requestdriver "github.com/darkerjoe/liongo/internal/request"
	"github.com/darkerjoe/liongo/internal/route"
	"github.com/darkerjoe/liongo/internal/x/netx"
)

// Options 应用装配参数
type Options struct {
	// RootDir 项目根目录；空=LIONGO_ROOT 或当前工作目录
	RootDir string
	// ConfigDir 配置目录；相对 RootDir；空=<RootDir>/configs；"-"=禁用
	ConfigDir string
	// Config 预加载配置；非空时忽略 ConfigDir
	Config *core.Config
	// FileSystem 可选；非空时覆盖 filesystem 配置
	FileSystem core.FileSystem
	// MaxBodySize 请求体上限；0 保持 request 默认值
	MaxBodySize int64
	// Entries 自定义入口驱动配置，key 为 Entry 名称。
	Entries map[string]map[string]any
	// Dispatcher 可选自定义分发器；为空时使用内置 Action Registry。
	Dispatcher core.Dispatcher
	// DispatchAuthz 可选：为自定义 Entry 提供统一鉴权。
	DispatchAuthz *DispatchAuthz
	// APIUseRoute 让 API Entry 走 Route -> Action 链路（默认 false，保持旧 HTTP 路由）。
	APIUseRoute bool
	// CLIUseRoute 让 CLI Entry 走 Route -> Action 链路（默认 false，保持命令注册表）。
	CLIUseRoute bool
	// Handlers 路由 handler 注册表；routes.json 的 handler 通过名字引用
	Handlers map[string]api.Handler
	// Targets 路由 target 注册表（如 mvc:order/list）；routes.json 的 target 通过名字引用
	Targets map[string]api.Handler
	// Middlewares 命名中间件注册表；app.json 的 middleware 通过名字引用
	Middlewares map[string]func(http.Handler) http.Handler
	// Fallbacks 命名 fallback 注册表；app.json 的 fallback 通过名字引用
	Fallbacks map[string]http.Handler
	// StrictConfig 严格校验未知配置文件和 app/routes 未知字段
	StrictConfig bool
	// Addr 监听地址, 默认 ":8080"
	Addr string
	// Table 进程级路由表；有 routes.json 时可省略
	Table *RouteTable
	// RequestName API 入口的 request driver；空="api"；CLI 入口固定 "cli"
	RequestName string
	// ResponseName 响应组件名, 默认 "text"
	ResponseName string
	// RouterName 路由组件名, 默认 "v0.0.1"
	RouterName string
	// Logger 可选日志组件
	Logger core.Logger
	// Lang 可选多语言组件；为空时自动使用内置 texter（en/zh）
	Lang core.Lang
	// ReadTimeout / WriteTimeout / IdleTimeout http.Server 超时
	ReadTimeout  time.Duration
	WriteTimeout time.Duration
	IdleTimeout  time.Duration
	// ShutdownTimeout 优雅退出超时, 默认 10s
	ShutdownTimeout time.Duration
	// Middleware 应用级中间件(http.Handler 风格)
	Middleware []func(http.Handler) http.Handler
	// Metrics 指标采集(可选, 传 nil 表示不采集)
	Metrics core.Metrics
	// Tracer 链路追踪(可选, 传 nil 表示不追踪)
	Tracer core.Tracer
	// Fallback 路由未命中时的兜底处理器(可选)
	// 典型用法: mvc.Dispatcher，按三段前缀派发控制器
	Fallback http.Handler
}

// normalize 补齐默认值并校验
func (o *Options) normalize() error {
	if o.Table == nil && !o.APIUseRoute && !o.CLIUseRoute {
		return errors.New("liongo: Options.Table or a Route mode is required")
	}
	if o.Table != nil && !o.Table.IsBuilt() {
		return errors.New("liongo: RouteTable must be built before New()")
	}
	if o.Addr == "" {
		o.Addr = ":8080"
	}
	if o.RequestName == "" {
		o.RequestName = "api"
	}
	if o.ResponseName == "" {
		o.ResponseName = "text"
	}
	if o.RouterName == "" {
		o.RouterName = "v0.0.1"
	}
	if o.ShutdownTimeout <= 0 {
		o.ShutdownTimeout = 10 * time.Second
	}
	return nil
}

// requestLocale 从请求中提取语言；优先级 ml 查询参数 > ml Cookie > Accept-Language。
func requestLocale(r *http.Request) string {
	if r == nil {
		return ""
	}
	return netx.ExtractLang(r, "ml", "ml")
}

// App 装配后的应用
type App struct {
	opts       Options
	handler    http.Handler
	runtime    *Runtime
	dispatcher core.Dispatcher
	commands   *entrycli.Registry
	routes     *route.Registry
	inFlight   atomic.Int64
}

// New 创建应用；配置加载/根目录解析见 Bootstrap。
func New(opts Options) (*App, error) {
	runtime, err := Bootstrap(opts)
	if err != nil {
		return nil, err
	}
	return runtime.App(), nil
}

// Handler 返回 http.Handler, 可交给使用方自己的 http.Server
func (a *App) Handler() http.Handler {
	if a.opts.APIUseRoute {
		return a.RouteHandler()
	}
	return a.handler
}

// RouteHandler 返回完全由 Route/Action 驱动的 http.Handler。
func (a *App) RouteHandler() http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		request, err := (api.Requester{}).Project(r.Context(), r)
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		if request.Attributes == nil {
			request.Attributes = make(map[string]any)
		}
		request.Attributes["api.request"] = r
		request.Attributes["api.response"] = w
		reply, err := a.DispatchRoute(r.Context(), request)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		if handled, _ := reply.Attr("api.handled"); handled == true {
			return
		}
		if err := (api.Responder{}).Respond(r.Context(), w, reply); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
		}
	})
}

// Run 兼容旧入口；等价于 app.API().Run(ctx)。
func (a *App) Run(ctx context.Context) error {
	return a.API().Run(ctx)
}

// build 组装默认入口链路: recover( 应用中间件( serve ) )
func (a *App) build() http.Handler {
	return a.handlerFor(a.opts.RequestName)
}

// handlerFor 为指定 request driver 组装链路。
func (a *App) handlerFor(requestName string) http.Handler {
	var h http.Handler = http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		a.serveFor(requestName, w, r)
	})
	for i := len(a.opts.Middleware) - 1; i >= 0; i-- {
		h = a.opts.Middleware[i](h)
	}
	return a.recover(h)
}

// serve 单次请求主流程（默认 request driver）
func (a *App) serve(w http.ResponseWriter, r *http.Request) {
	a.serveFor(a.opts.RequestName, w, r)
}

// serveFor 按指定 request driver 执行单次请求。
func (a *App) serveFor(requestName string, w http.ResponseWriter, r *http.Request) {
	r = requestdriver.WithMaxBodySize(r, a.opts.MaxBodySize)
	start := time.Now()
	route := ""
	a.inFlight.Add(1)
	rec := &statusRecorder{ResponseWriter: w, status: http.StatusOK}
	// 无论走哪条失败分支, 都记录访问日志与指标
	defer func() {
		a.accessLog(r, rec.status, start)
		a.inFlight.Add(-1)
		a.observe(r, rec.status, start, route)
	}()

	// 链路追踪(可选)
	var endSpan func(error)
	if a.opts.Tracer != nil {
		var ctx context.Context
		ctx, endSpan = a.opts.Tracer.Start(r.Context(), "http.request")
		r = r.WithContext(ctx)
		defer func() {
			if endSpan != nil {
				endSpan(nil)
			}
		}()
	}

	// 健康检查不经过路由(也不要求三段前缀)
	if r.URL.Path == "/healthz" {
		rec.Header().Set("Content-Type", "application/json; charset=utf-8")
		rec.WriteHeader(http.StatusOK)
		_, _ = rec.Write([]byte(`{"status":"ok"}`))
		return
	}

	req, err := NewRequest(requestName, r, rec)
	if err != nil {
		a.fail(rec, r, http.StatusInternalServerError, err)
		return
	}
	// 解析参数并检查请求体是否超限
	req.InitRawQuery()
	if req.BodyTooLarge() {
		a.fail(rec, r, http.StatusRequestEntityTooLarge, errors.New("request body too large"))
		return
	}

	rt, err := NewRouterWithTable(a.opts.Table, req)
	if err != nil {
		a.fail(rec, r, http.StatusInternalServerError, err)
		return
	}
	handler, _, ok := rt.Dispatch()
	if patternProvider, supported := rt.(interface{ MatchedPattern() string }); supported {
		route = patternProvider.MatchedPattern()
	}
	if !ok || handler == nil {
		if a.opts.Fallback != nil {
			a.opts.Fallback.ServeHTTP(rec, r)
			return
		}
		a.fail(rec, r, http.StatusNotFound, nil)
		return
	}

	res, err := NewResponse(a.opts.ResponseName, req, nil)
	if err != nil {
		a.fail(rec, r, http.StatusInternalServerError, err)
		return
	}

	handler(req, res)

	// handler 未输出时兜底: 有数据则自动 Send, 否则 204
	if !rec.wrote {
		if res.Data() != nil {
			_ = res.Send()
		}
		if !rec.wrote {
			rec.WriteHeader(http.StatusNoContent)
		}
	}
}

// observe 上报请求指标(可选)
func (a *App) observe(r *http.Request, status int, start time.Time, route string) {
	if a.opts.Metrics == nil {
		return
	}
	if route == "" {
		route = "unmatched"
	}
	tags := map[string]string{
		"method": r.Method,
		"route":  route,
		"status": strconv.Itoa(status),
	}
	a.opts.Metrics.Counter("liongo_http_requests_total", 1, tags)
	a.opts.Metrics.Histogram("liongo_http_request_duration_seconds", time.Since(start).Seconds(), tags)
	a.opts.Metrics.Gauge("liongo_http_in_flight", float64(a.inFlight.Load()), nil)
}

// recover 捕获 panic 并返回 500
func (a *App) recover(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			if rec := recover(); rec != nil {
				if a.opts.Logger != nil {
					a.opts.Logger.Error("panic recovered",
						"path", r.URL.Path,
						"panic", fmt.Sprint(rec),
						"stack", string(debug.Stack()),
					)
				}
				w.Header().Set("Content-Type", "application/json; charset=utf-8")
				w.WriteHeader(http.StatusInternalServerError)
				body, _ := json.Marshal(core.Envelope{
					Code:    50000,
					Message: core.TranslateKey(a.opts.Lang, requestLocale(r), core.ErrKeyInternal, "internal server error"),
					Data:    nil,
					TraceID: core.TraceIDFromHTTP(r),
				})
				_, _ = w.Write(body)
			}
		}()
		next.ServeHTTP(w, r)
	})
}

// fail 输出统一错误响应
func (a *App) fail(w http.ResponseWriter, r *http.Request, status int, err error) {
	if err != nil && a.opts.Logger != nil {
		a.opts.Logger.Error("request failed",
			"path", r.URL.Path,
			"status", status,
			"err", err.Error(),
		)
	}
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)

	body, marshalErr := json.Marshal(core.Envelope{
		Code:    status * 100,
		Message: core.HTTPErrorMessage(a.opts.Lang, requestLocale(r), status),
		Data:    nil,
		TraceID: core.TraceIDFromHTTP(r),
	})
	if marshalErr != nil {
		body = []byte(`{"code":50000,"message":"internal server error","data":null}`)
	}
	_, _ = w.Write(body)
}

// accessLog 访问日志
func (a *App) accessLog(r *http.Request, status int, start time.Time) {
	if a.opts.Logger == nil {
		return
	}
	a.opts.Logger.Info("request",
		slog.String("method", r.Method),
		slog.String("path", r.URL.Path),
		slog.Int("status", status),
		slog.Int64("cost_ms", time.Since(start).Milliseconds()),
		slog.String("client_ip", r.RemoteAddr),
	)
}

// statusRecorder 记录状态码与是否已输出
type statusRecorder struct {
	http.ResponseWriter
	status int
	wrote  bool
}

func (s *statusRecorder) WriteHeader(code int) {
	if !s.wrote {
		s.status = code
		s.wrote = true
	}
	s.ResponseWriter.WriteHeader(code)
}
func (s *statusRecorder) Write(data []byte) (int, error) {
	if !s.wrote {
		s.status = http.StatusOK
		s.wrote = true
	}
	return s.ResponseWriter.Write(data)
}
