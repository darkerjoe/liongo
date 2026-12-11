// +----------------------------------------------------------------------
// | darkerjoe [ TheNightGaveMeBlackEyes,ButIUseThemToSearchForLight ]
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Author: darkerjoe <gzxuchao@163.com>
// +----------------------------------------------------------------------
// | Description: MVC 派发器(反射动作 + 三段前缀回退)
// +----------------------------------------------------------------------
package mvc

import (
	"fmt"
	"github.com/darkerjoe/liongo/internal/entry/api"
	"github.com/darkerjoe/liongo/internal/request"
	_ "github.com/darkerjoe/liongo/internal/response"
	"net/http"
	"reflect"
	"strings"
	"sync"

	"github.com/darkerjoe/liongo/core"
	"github.com/darkerjoe/liongo/mvc/view"
)

// ControllerFactory 每请求创建一个控制器实例
// 适用于控制器/应用服务持有请求级状态的场景
type ControllerFactory func(ctx *Context) any

// Options 派发器配置
type Options struct {
	// View 视图实现; 为空时使用 JSON 视图
	View view.View
	// Validate 校验器, 可选
	Validate core.Validate
	// Logger 日志组件, 可选
	Logger core.Logger
	// Lang 多语言组件, 可选; 为空时自动使用内置 texter
	Lang core.Lang
}

type actionMeta struct {
	method reflect.Method
}

type controllerMeta struct {
	prototype reflect.Value
	factory   ControllerFactory
	elem      reflect.Type
	indexed   bool
	actions   map[string]actionMeta
	before    *reflect.Method
	after     *reflect.Method
}

// Dispatcher 前缀派发器
type Dispatcher struct {
	mu          sync.RWMutex
	controllers map[string]*controllerMeta
	view        view.View
	validate    core.Validate
	logger      core.Logger
	lang        core.Lang
}

var (
	contextType = reflect.TypeOf((*Context)(nil))
	errorType   = reflect.TypeOf((*error)(nil)).Elem()
)

// New 创建派发器
func New(opts Options) *Dispatcher {
	v := opts.View
	if v == nil {
		v = view.NewJSON()
	}
	if opts.Lang == nil {
		if lang, err := core.NewLang("texter", nil); err == nil {
			opts.Lang = lang
		}
	}
	return &Dispatcher{
		controllers: make(map[string]*controllerMeta),
		view:        v,
		validate:    opts.Validate,
		logger:      opts.Logger,
		lang:        opts.Lang,
	}
}

// Controller 注册控制器原型; 每请求复制一份实例
// prototype 必须是结构体或结构体指针, 其导出方法中符合
// func(*Context) error / func(*Context) (any, error) 的会作为动作
func (d *Dispatcher) Controller(name string, prototype any) *Dispatcher {
	if name == "" {
		panic("mvc: controller name cannot be empty")
	}
	if prototype == nil {
		panic("mvc: controller prototype is nil")
	}
	rv := reflect.ValueOf(prototype)
	var elem reflect.Type
	var proto reflect.Value
	switch rv.Kind() {
	case reflect.Ptr:
		if rv.IsNil() {
			panic("mvc: controller prototype is nil pointer")
		}
		elem = rv.Type().Elem()
		proto = rv
	default:
		elem = rv.Type()
		ptr := reflect.New(elem)
		ptr.Elem().Set(rv)
		proto = ptr
	}
	if elem.Kind() != reflect.Struct {
		panic("mvc: controller prototype must be a struct or struct pointer")
	}
	meta := buildIndex(proto.Type())
	meta.prototype = proto
	d.register(name, meta)
	return d
}

// ControllerFactory 注册控制器工厂; 每请求调用一次工厂
// 控制器类型在首次请求时建立方法索引, 之后类型必须保持一致
func (d *Dispatcher) ControllerFactory(name string, factory ControllerFactory) *Dispatcher {
	if name == "" {
		panic("mvc: controller name cannot be empty")
	}
	if factory == nil {
		panic("mvc: controller factory is nil")
	}
	d.register(name, &controllerMeta{factory: factory})
	return d
}

func (d *Dispatcher) register(name string, meta *controllerMeta) {
	d.mu.Lock()
	defer d.mu.Unlock()
	key := strings.ToLower(name)
	if _, exists := d.controllers[key]; exists {
		panic("mvc: controller already registered: " + name)
	}
	d.controllers[key] = meta
}

// buildIndex 按控制器指针类型建立动作/钩子索引
func buildIndex(typ reflect.Type) *controllerMeta {
	meta := &controllerMeta{
		elem:    typ,
		indexed: true,
		actions: make(map[string]actionMeta),
	}
	for i := 0; i < typ.NumMethod(); i++ {
		method := typ.Method(i)
		switch method.Name {
		case "Before":
			if validHook(method) {
				m := method
				meta.before = &m
			}
			continue
		case "After":
			if validHook(method) {
				m := method
				meta.after = &m
			}
			continue
		}
		if !validAction(method) {
			// 非动作方法(辅助方法)直接忽略, 不参与 URL 派发
			continue
		}
		full := strings.ToLower(method.Name)
		addAction(meta, full, method)
		if strings.HasSuffix(full, "action") {
			if base := strings.TrimSuffix(full, "action"); base != "" {
				addAction(meta, base, method)
			}
		}
	}
	return meta
}

func addAction(meta *controllerMeta, name string, method reflect.Method) {
	if name == "" {
		return
	}
	if existing, ok := meta.actions[name]; ok && existing.method.Name != method.Name {
		panic(fmt.Sprintf("mvc: duplicate action %q (%s / %s)", name, existing.method.Name, method.Name))
	}
	meta.actions[name] = actionMeta{method: method}
}

// validAction 校验动作签名
func validAction(method reflect.Method) bool {
	mt := method.Type
	if mt.NumIn() != 2 || mt.In(1) != contextType {
		return false
	}
	switch mt.NumOut() {
	case 1:
		return mt.Out(0) == errorType
	case 2:
		return mt.Out(1) == errorType
	}
	return false
}

// validHook 校验 Before/After 签名
func validHook(method reflect.Method) bool {
	mt := method.Type
	return mt.NumIn() == 2 && mt.In(1) == contextType && mt.NumOut() == 1 && mt.Out(0) == errorType
}

// ensureIndex 工厂控制器首次请求时建立方法索引
func (d *Dispatcher) ensureIndex(meta *controllerMeta, typ reflect.Type) *controllerMeta {
	d.mu.RLock()
	indexed, elem := meta.indexed, meta.elem
	d.mu.RUnlock()
	if indexed {
		if elem != typ {
			panic("mvc: controller factory returned inconsistent type: " + typ.String())
		}
		return meta
	}

	d.mu.Lock()
	defer d.mu.Unlock()
	if !meta.indexed {
		built := buildIndex(typ)
		meta.elem = typ
		meta.indexed = true
		meta.actions = built.actions
		meta.before = built.before
		meta.after = built.after
	} else if meta.elem != typ {
		panic("mvc: controller factory returned inconsistent type: " + typ.String())
	}
	return meta
}

// Handler 返回可挂到 App.Options.Fallback 的处理器
func (d *Dispatcher) Handler() api.Handler {
	return func(req api.Request, res api.Response) {
		d.Dispatch(req, res)
	}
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
	d.Dispatch(req, res)
}

// HandlerFor 返回固定 controller/action 的 handler，供路由 target 使用。
func (d *Dispatcher) HandlerFor(controller, action string) api.Handler {
	controller = strings.ToLower(strings.TrimSpace(controller))
	action = strings.ToLower(strings.TrimSpace(action))
	return func(req api.Request, res api.Response) {
		d.dispatch(req, res, controller, action)
	}
}

// Dispatch 按三段前缀派发: entry/controller/action/args...
func (d *Dispatcher) Dispatch(req api.Request, res api.Response) {
	controllerName := strings.ToLower(trimSuffix(req, req.ControllerName()))
	actionName := strings.ToLower(trimSuffix(req, req.ActionName()))
	d.dispatch(req, res, controllerName, actionName)
}

func (d *Dispatcher) dispatch(req api.Request, res api.Response, controllerName, actionName string) {
	defer func() {
		if rec := recover(); rec != nil {
			if d.logger != nil {
				d.logger.Error("mvc: dispatch panic", "error", fmt.Sprint(rec))
			}
			d.fail(req, res, http.StatusInternalServerError, nil)
		}
	}()

	if controllerName == "" || actionName == "" {
		d.fail(req, res, http.StatusNotFound, nil)
		return
	}

	d.mu.RLock()
	meta, ok := d.controllers[controllerName]
	d.mu.RUnlock()
	if !ok {
		d.fail(req, res, http.StatusNotFound, nil)
		return
	}

	ctx := &Context{
		Request:  req,
		Response: res,
		Args:     pathArgs(req),
		viewer:   d.view,
		validate: d.validate,
	}

	var instance reflect.Value
	if meta.factory != nil {
		raw := meta.factory(ctx)
		if raw == nil {
			d.fail(req, res, http.StatusInternalServerError, core.ErrInternal("controller factory returned nil", nil))
			return
		}
		instance = reflect.ValueOf(raw)
		if instance.Kind() != reflect.Ptr {
			d.fail(req, res, http.StatusInternalServerError, core.ErrInternal("controller must be a pointer", nil))
			return
		}
		meta = d.ensureIndex(meta, instance.Type())
	} else {
		instance = reflect.New(meta.prototype.Type().Elem())
		instance.Elem().Set(meta.prototype.Elem())
	}

	action, ok := meta.actions[actionName]
	if !ok {
		d.fail(req, res, http.StatusNotFound, nil)
		return
	}

	if meta.before != nil {
		if err := callHook(*meta.before, instance, ctx); err != nil && err != ErrHandled {
			d.fail(req, res, statusOf(err), err)
			return
		} else if err == ErrHandled {
			return
		}
	}

	result, err := callAction(action, instance, ctx)
	if err == ErrHandled {
		return
	}
	if err != nil {
		d.fail(req, res, statusOf(err), err)
		return
	}

	if meta.after != nil {
		if err := callHook(*meta.after, instance, ctx); err != nil && err != ErrHandled {
			d.fail(req, res, statusOf(err), err)
			return
		}
	}

	d.render(req, res, controllerName+"/"+actionName, result)
}

func callHook(method reflect.Method, instance reflect.Value, ctx *Context) error {
	outs := method.Func.Call([]reflect.Value{instance, reflect.ValueOf(ctx)})
	if len(outs) == 0 || outs[0].IsNil() {
		return nil
	}
	return outs[0].Interface().(error)
}

func callAction(action actionMeta, instance reflect.Value, ctx *Context) (any, error) {
	outs := action.method.Func.Call([]reflect.Value{instance, reflect.ValueOf(ctx)})
	if len(outs) == 1 {
		if outs[0].IsNil() {
			return nil, nil
		}
		return nil, outs[0].Interface().(error)
	}
	var result any
	switch outs[0].Kind() {
	case reflect.Interface, reflect.Ptr, reflect.Slice, reflect.Map, reflect.Func, reflect.Chan:
		if !outs[0].IsNil() {
			result = outs[0].Interface()
		}
	default:
		result = outs[0].Interface()
	}
	if !outs[1].IsNil() {
		return result, outs[1].Interface().(error)
	}
	return result, nil
}

func (d *Dispatcher) render(req api.Request, res api.Response, name string, result any) {
	switch value := result.(type) {
	case nil:
		res.SetCode(http.StatusNoContent)
		_ = res.Send()
	case NoContent, *NoContent:
		res.SetCode(http.StatusNoContent)
		_ = res.Send()
	case Redirect:
		code := value.Code
		if code == 0 {
			code = http.StatusFound
		}
		res.SetHeaders("Location", value.URL)
		res.SetCode(code)
		_ = res.Send()
	case *Redirect:
		code := value.Code
		if code == 0 {
			code = http.StatusFound
		}
		res.SetHeaders("Location", value.URL)
		res.SetCode(code)
		_ = res.Send()
	case ViewData:
		if err := d.view.Render(req, res, value.Template, value.Data); err != nil {
			d.fail(req, res, http.StatusInternalServerError, core.ErrInternal("view render failed", nil))
		}
	case *ViewData:
		if err := d.view.Render(req, res, value.Template, value.Data); err != nil {
			d.fail(req, res, http.StatusInternalServerError, core.ErrInternal("view render failed", nil))
		}
	default:
		if err := d.view.Render(req, res, name, result); err != nil {
			d.fail(req, res, http.StatusInternalServerError, core.ErrInternal("view render failed", nil))
		}
	}
}

func (d *Dispatcher) fail(req api.Request, res api.Response, status int, err error) {
	locale := ""
	if req != nil {
		locale = req.Lang()
	}

	if appErr, ok := core.AsAppError(err); ok && appErr.HTTPStatus > 0 {
		status = appErr.HTTPStatus
	}

	message := core.HTTPErrorMessage(d.lang, locale, status)
	if status >= http.StatusInternalServerError {
		message = core.TranslateKey(d.lang, locale, core.ErrKeyInternal, "Internal Server Error")
		if err != nil && d.logger != nil {
			d.logger.Error("mvc: request failed", "status", status, "err", err.Error())
		}
	} else if err != nil {
		message = core.ErrorMessage(d.lang, locale, err)
	}

	if renderer, ok := d.view.(view.ErrorRenderer); ok {
		_ = renderer.RenderError(req, res, status, message)
		return
	}

	if view.WantsJSON(req) {
		res.SetHeaders("Content-Type", "application/json; charset=utf-8")
		res.SetCode(status)
		res.SetData(core.Envelope{Code: status * 100, Message: message, Data: nil, TraceID: api.TraceID(req)})
		_ = res.Send()
		return
	}

	res.SetHeaders("Content-Type", "text/plain; charset=utf-8")
	res.SetCode(status)
	res.SetData(message)
	_ = res.Send()
}

func statusOf(err error) int {
	return core.HTTPStatusOf(err)
}

// trimSuffix 去掉 .json / .html 等 URL 后缀
func trimSuffix(req api.Request, segment string) string {
	suffix := req.UrlSuffix()
	if suffix == "" {
		return segment
	}
	return strings.TrimSuffix(segment, "."+suffix)
}

// pathArgs 取第 4 段起的路径参数, 自动去掉 .json/.html 后缀
func pathArgs(req api.Request) []string {
	path := req.Path()
	if suffix := req.UrlSuffix(); suffix != "" {
		path = strings.TrimSuffix(path, "."+suffix)
	}
	segments := strings.Split(strings.Trim(path, "/"), "/")
	if len(segments) <= 3 {
		return nil
	}
	return segments[3:]
}
