// +----------------------------------------------------------------------
// | darkerjoe [ TheNightGaveMeBlackEyes,ButIUseThemToSearchForLight ]
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Author: darkerjoe <xujoehall@gmail.com> | <gzxuchao@163.com>
// +----------------------------------------------------------------------
// | Description: URL 惯例派发: context/usecase -> Service
// +----------------------------------------------------------------------

package dispatch

import (
	"context"
	"fmt"
	"github.com/darkerjoe/liongo/internal/entry/api"
	"github.com/darkerjoe/liongo/internal/request"
	_ "github.com/darkerjoe/liongo/internal/response"
	"net/http"
	"strings"

	"github.com/darkerjoe/liongo/core"
	appservice "github.com/darkerjoe/liongo/ddd/application/service"
	dddresponse "github.com/darkerjoe/liongo/ddd/interfaces/response"
)

// Dispatcher 按 URL 惯例派发到注册的用例服务
type Dispatcher struct {
	registry *appservice.Registry
	lang     core.Lang
}

// DispatcherOption 派发器可选配置
type DispatcherOption func(*Dispatcher)

// WithLang 设置错误消息的多语言组件
func WithLang(lang core.Lang) DispatcherOption {
	return func(d *Dispatcher) { d.lang = lang }
}

// NewDispatcher 创建派发器
func NewDispatcher(registry *appservice.Registry, opts ...DispatcherOption) *Dispatcher {
	d := &Dispatcher{registry: registry}
	for _, opt := range opts {
		opt(d)
	}
	return d
}

// Handler 返回可作为 App fallback 使用的 handler
func (d *Dispatcher) Dispatch(req api.Request, res api.Response) {
	env, status := d.dispatch(req)
	d.write(req, res, env, status)
}

// ServeHTTP implements http.Handler for new applications.
func (d *Dispatcher) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	req := request.NewApi(w, r)
	req.InitRawQuery()
	res, err := api.NewResponse("text", req, nil)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	env, status := d.dispatch(req)
	d.write(req, res, env, status)
}

// HandlerFor 返回固定 context/usecase 的 handler，供路由 target 使用。
func (d *Dispatcher) DispatchFor(contextName, usecase string, req api.Request, res api.Response) {
	contextName = strings.ToLower(strings.TrimSpace(contextName))
	usecase = strings.ToLower(strings.TrimSpace(usecase))
	env, status := d.dispatchFor(req, contextName, usecase)
	d.write(req, res, env, status)
}

func (d *Dispatcher) write(req api.Request, res api.Response, env core.Envelope, status int) {
	if err := dddresponse.Write(res, env, status); err != nil {
		_ = err
	}
}

func (d *Dispatcher) dispatch(req api.Request) (env core.Envelope, status int) {
	if req == nil {
		return d.dispatchFor(req, "", "")
	}
	contextName, usecase := routeParts(req)
	return d.dispatchFor(req, contextName, usecase)
}

func (d *Dispatcher) dispatchFor(req api.Request, contextName, usecase string) (env core.Envelope, status int) {
	var lang core.Lang
	if d != nil {
		lang = d.lang
	}
	locale := ""
	if req != nil {
		locale = req.Lang()
	}
	defer func() {
		if recovered := recover(); recovered != nil {
			env, status = dddresponse.FailFor(lang, locale, fmt.Errorf("panic: %v", recovered))
		}
	}()

	if d == nil || d.registry == nil {
		return dddresponse.FailFor(lang, locale, core.NewAppErrorSpec(core.ErrSpecInternal))
	}
	if req == nil {
		return dddresponse.FailFor(lang, locale, core.NewAppErrorSpec(core.ErrSpecRequestNil))
	}

	service, ok := d.registry.Resolve(contextName, usecase)
	if !ok {
		return dddresponse.FailFor(lang, locale, core.NewAppErrorSpec(core.ErrSpecServiceNotFound))
	}

	ctx := req.Ctx()
	if ctx == nil {
		ctx = context.Background()
	}
	result, err := service.Execute(ctx, inputFrom(req, contextName, usecase))
	if err != nil {
		return dddresponse.FailFor(lang, locale, err)
	}

	switch page := result.(type) {
	case appservice.Page:
		env = dddresponse.WithPage(page.Items, page.Total, page.Page, page.Size)
	case *appservice.Page:
		if page == nil {
			env = dddresponse.Success(nil)
		} else {
			env = dddresponse.WithPage(page.Items, page.Total, page.Page, page.Size)
		}
	default:
		env = dddresponse.Success(result)
	}
	env.TraceID = requestMeta(req).TraceID
	return env, http.StatusOK
}

func inputFrom(req api.Request, contextName, usecase string) appservice.Input {
	params := req.LawParams()
	if params == nil {
		params = make(map[string]any)
	}
	return appservice.Input{
		Params: params,
		Args:   requestArgs(req, contextName, usecase),
		Meta:   requestMeta(req),
	}
}

func routeParts(req api.Request) (string, string) {
	controller := strings.ToLower(strings.TrimSpace(req.ControllerName()))
	action := strings.ToLower(strings.TrimSpace(req.ActionName()))
	suffix := strings.TrimSpace(req.UrlSuffix())
	if suffix != "" {
		controller = strings.TrimSuffix(controller, "."+suffix)
		action = strings.TrimSuffix(action, "."+suffix)
	}
	if controller != "" && action != "" {
		return controller, action
	}
	segments := pathSegments(req)
	if len(segments) >= 3 {
		controller := segments[1]
		action := segments[2]
		if suffix != "" {
			controller = strings.TrimSuffix(controller, "."+suffix)
			action = strings.TrimSuffix(action, "."+suffix)
		}
		return strings.ToLower(controller), strings.ToLower(action)
	}
	if len(segments) == 2 {
		return strings.ToLower(segments[0]), strings.ToLower(segments[1])
	}
	return controller, action
}

func requestArgs(req api.Request, contextName, usecase string) []string {
	segments := pathSegments(req)
	suffix := strings.TrimSpace(req.UrlSuffix())
	for i := 0; i+1 < len(segments); i++ {
		if !matchSegment(segments[i], contextName, suffix) || !matchSegment(segments[i+1], usecase, suffix) {
			continue
		}
		args := append([]string(nil), segments[i+2:]...)
		if suffix != "" && len(args) > 0 {
			last := args[len(args)-1]
			last = strings.TrimSuffix(last, "."+suffix)
			args[len(args)-1] = last
		}
		return args
	}
	return nil
}

func matchSegment(segment, name, suffix string) bool {
	if suffix != "" {
		segment = strings.TrimSuffix(segment, "."+suffix)
	}
	return strings.EqualFold(segment, name)
}

func pathSegments(req api.Request) []string {
	path := ""
	if url := req.LawUrl(); url != nil {
		path = url.Path
	}
	if path == "" {
		path = req.Path()
	}
	parts := strings.Split(strings.Trim(path, "/"), "/")
	segments := make([]string, 0, len(parts))
	for _, part := range parts {
		if part != "" {
			segments = append(segments, part)
		}
	}
	return segments
}

func requestMeta(req api.Request) appservice.Meta {
	return appservice.Meta{
		Lang:    req.Lang(),
		UserID:  req.Username(),
		TraceID: api.TraceID(req),
	}
}
