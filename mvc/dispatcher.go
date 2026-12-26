// +----------------------------------------------------------------------
// | darkerjoe [ TheNightGaveMeBlackEyes,ButIUseThemToSearchForLight ]
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Author: darkerjoe <xujoehall@gmail.com> | <gzxuchao@163.com>
// +----------------------------------------------------------------------
// | Description: MVC dispatcher with routes, middleware, security and observability
// +----------------------------------------------------------------------
package mvc

import (
	"errors"
	"fmt"
	"net/http"
	"reflect"
	"strings"
	"sync"
	"time"

	"github.com/darkerjoe/liongo/core"
	"github.com/darkerjoe/liongo/internal/entry/api"
	"github.com/darkerjoe/liongo/internal/request"
	_ "github.com/darkerjoe/liongo/internal/response"
	"github.com/darkerjoe/liongo/mvc/view"
)

// ControllerFactory creates a request-scoped controller.
type ControllerFactory func(ctx *Context) any

// Options configures a MVC dispatcher.
type Options struct {
	// View is the view implementation; JSON is used when empty.
	View view.View
	// Validate is the optional struct validator.
	Validate core.Validate
	// Logger is the optional logger used for errors and action logs.
	Logger core.Logger
	// Lang is the optional localization component.
	Lang core.Lang
	// Middleware runs around every controller action (Before/action/After).
	Middleware []ActionMiddleware
	// Security provides authentication, CSRF and authorization extension points.
	Security *Security
	// Metrics receives action-level counters and durations.
	Metrics core.Metrics
	// Tracer receives action-level spans.
	Tracer core.Tracer
}

type actionMeta struct {
	method reflect.Method
}

type controllerMeta struct {
	prototype   reflect.Value
	factory     ControllerFactory
	elem        reflect.Type
	indexed     bool
	actions     map[string]actionMeta
	specs       map[string]ActionSpec
	pendingSpec map[string]ActionSpec
	before      *reflect.Method
	after       *reflect.Method
}

// Dispatcher dispatches MVC requests.
type Dispatcher struct {
	mu          sync.RWMutex
	controllers map[string]*controllerMeta
	routes      []Route
	view        view.View
	validate    core.Validate
	logger      core.Logger
	lang        core.Lang
	middleware  []ActionMiddleware
	security    *Security
	metrics     core.Metrics
	tracer      core.Tracer
}

var (
	contextType = reflect.TypeOf((*Context)(nil))
	errorType   = reflect.TypeOf((*error)(nil)).Elem()
)

// New creates a dispatcher.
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
		middleware:  append([]ActionMiddleware(nil), opts.Middleware...),
		security:    opts.Security,
		metrics:     opts.Metrics,
		tracer:      opts.Tracer,
	}
}

// Controller registers a controller prototype. Each request receives a copy.
func (d *Dispatcher) Controller(name string, prototype any) *Dispatcher {
	if name == "" {
		panic("mvc: controller name cannot be empty")
	}
	if prototype == nil {
		panic("mvc: controller prototype is nil")
	}
	rv := reflect.ValueOf(prototype)
	var (
		elem  reflect.Type
		proto reflect.Value
	)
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
	meta := &controllerMeta{
		prototype: proto, specs: make(map[string]ActionSpec),
		pendingSpec: make(map[string]ActionSpec),
	}
	built := buildIndex(proto.Type())
	meta.elem = built.elem
	meta.indexed = built.indexed
	meta.actions = built.actions
	meta.before = built.before
	meta.after = built.after
	d.register(name, meta)
	return d
}

// ControllerFactory registers a request-scoped controller factory.
func (d *Dispatcher) ControllerFactory(name string, factory ControllerFactory) *Dispatcher {
	if name == "" {
		panic("mvc: controller name cannot be empty")
	}
	if factory == nil {
		panic("mvc: controller factory is nil")
	}
	d.register(name, &controllerMeta{
		factory: factory, specs: make(map[string]ActionSpec),
		pendingSpec: make(map[string]ActionSpec),
	})
	return d
}

// Action declares method, content-type, template, guards and middleware for an
// action. It can be called before a factory controller is first resolved.
func (d *Dispatcher) Action(controller, action string, spec ActionSpec) *Dispatcher {
	if d == nil {
		panic("mvc: dispatcher is nil")
	}
	controller = strings.ToLower(strings.TrimSpace(controller))
	action = strings.ToLower(strings.TrimSpace(action))
	if controller == "" || action == "" {
		panic("mvc: controller and action are required")
	}
	d.mu.Lock()
	defer d.mu.Unlock()
	meta, ok := d.controllers[controller]
	if !ok {
		panic("mvc: controller is not registered: " + controller)
	}
	meta.specs[action] = spec
	if meta.indexed {
		target, exists := meta.actions[action]
		if !exists {
			delete(meta.specs, action)
			panic("mvc: action is not registered: " + action)
		}
		for name, item := range meta.actions {
			if item.method.Name == target.method.Name {
				meta.specs[name] = spec
			}
		}
	} else {
		meta.pendingSpec[action] = spec
	}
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

// buildIndex indexes methods by controller type.
func buildIndex(typ reflect.Type) *controllerMeta {
	meta := &controllerMeta{
		elem: typ, indexed: true, actions: make(map[string]actionMeta),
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

func validHook(method reflect.Method) bool {
	mt := method.Type
	return mt.NumIn() == 2 && mt.In(1) == contextType && mt.NumOut() == 1 && mt.Out(0) == errorType
}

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
		for name, spec := range meta.pendingSpec {
			if target, ok := meta.actions[name]; ok {
				for actionName, item := range meta.actions {
					if item.method.Name == target.method.Name {
						meta.specs[actionName] = spec
					}
				}
			}
		}
	} else if meta.elem != typ {
		panic("mvc: controller factory returned inconsistent type: " + typ.String())
	}
	return meta
}

// Validate performs startup validation for views that support it, such as
// pre-parsing every HTML template. Call it during application bootstrap.
func (d *Dispatcher) Validate() error {
	if d == nil || d.view == nil {
		return nil
	}
	if validator, ok := d.view.(interface{ Validate() error }); ok {
		return validator.Validate()
	}
	return nil
}

// ServeHTTP implements http.Handler.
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

// DispatchFor dispatches a fixed controller/action. Route-level constraints do
// not apply; action-level method/content-type/template/guards do apply.
func (d *Dispatcher) DispatchFor(controller, action string, req api.Request, res api.Response) {
	controller = strings.ToLower(strings.TrimSpace(controller))
	action = strings.ToLower(strings.TrimSpace(action))
	d.dispatchAction(req, res, nil, controller, action, nil)
}

// Dispatch resolves declarative routes first, then the legacy
// entry/controller/action path.
func (d *Dispatcher) Dispatch(req api.Request, res api.Response) {
	if d.serveRoutes(req, res) {
		return
	}
	controllerName := strings.ToLower(trimSuffix(req, req.ControllerName()))
	actionName := strings.ToLower(trimSuffix(req, req.ActionName()))
	d.dispatchAction(req, res, nil, controllerName, actionName, nil)
}

func (d *Dispatcher) dispatchAction(req api.Request, res api.Response, ctx *Context, controllerName, actionName string, route *Route) {
	defer func() {
		if rec := recover(); rec != nil {
			if d.logger != nil {
				d.logger.Error("mvc: dispatch panic", "error", fmt.Sprint(rec))
			}
			d.fail(req, res, http.StatusInternalServerError, nil)
		}
	}()

	if req.BodyTooLarge() {
		d.fail(req, res, http.StatusRequestEntityTooLarge, nil)
		return
	}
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

	if ctx == nil {
		ctx = &Context{Request: req, Response: res, Args: pathArgs(req)}
	}
	ctx.viewer = d.view
	ctx.validate = d.validate
	ctx.Controller = controllerName
	ctx.Action = actionName
	if route != nil {
		ctx.Route = route.Name
		if route.Template != "" {
			ctx.Template = route.Template
		}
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

	actionSpec := meta.specs[actionName]
	spec := mergeRouteActionSpec(route, actionSpec)
	if len(spec.Methods) > 0 && !methodAllowed(req.Method(), spec.Methods) {
		res.SetHeaders("Allow", strings.Join(spec.Methods, ", "))
		d.fail(req, res, http.StatusMethodNotAllowed, nil)
		return
	}
	if len(spec.ContentTypes) > 0 && hasBodyMethod(req.Method()) && !contentTypeAllowed(req.HR().Header.Get("Content-Type"), spec.ContentTypes) {
		d.fail(req, res, http.StatusUnsupportedMediaType, nil)
		return
	}
	if ctx.Template == "" {
		ctx.Template = spec.Template
	}
	if ctx.Template == "" {
		ctx.Template = controllerName + "/" + actionName
	}

	if err := d.applySecurity(ctx); err != nil {
		if errors.Is(err, ErrHandled) {
			return
		}
		status := statusOf(err)
		if status == http.StatusOK {
			status = http.StatusForbidden
		}
		d.fail(req, res, status, err)
		return
	}
	for _, guard := range spec.Guards {
		if guard == nil {
			continue
		}
		if err := guard(ctx); err != nil {
			if errors.Is(err, ErrHandled) {
				return
			}
			d.fail(req, res, statusOf(err), err)
			return
		}
	}

	invoke := func(ctx *Context) (any, error) {
		if meta.before != nil {
			if err := callHook(*meta.before, instance, ctx); err != nil {
				return nil, err
			}
		}
		result, err := callAction(action, instance, ctx)
		if err != nil {
			return result, err
		}
		if meta.after != nil {
			if err := callHook(*meta.after, instance, ctx); err != nil {
				return result, err
			}
		}
		return result, nil
	}

	chain := invoke
	middleware := append([]ActionMiddleware(nil), d.middleware...)
	middleware = append(middleware, spec.Middleware...)
	for index := len(middleware) - 1; index >= 0; index-- {
		if middleware[index] != nil {
			chain = middleware[index](chain)
		}
	}
	chain = d.observe(controllerName, actionName, chain)
	result, err := chain(ctx)
	if errors.Is(err, ErrHandled) {
		return
	}
	if err != nil {
		d.fail(req, res, statusOf(err), err)
		return
	}
	d.render(req, res, ctx, result)
}

func (d *Dispatcher) applySecurity(ctx *Context) error {
	if d.security == nil {
		return nil
	}
	if d.security.Session != nil {
		session, err := d.security.Session(ctx)
		if err != nil {
			return err
		}
		ctx.Session = session
	}
	if d.security.Authenticate != nil {
		if err := d.security.Authenticate(ctx); err != nil {
			return err
		}
	}
	if isUnsafeMethod(ctx.Request.Method()) && d.security.CSRF != nil {
		if err := d.security.CSRF(ctx); err != nil {
			return err
		}
	}
	if d.security.Authorize != nil {
		if err := d.security.Authorize(ctx); err != nil {
			return err
		}
	}
	return nil
}

func (d *Dispatcher) observe(controllerName, actionName string, next ActionFunc) ActionFunc {
	if d.metrics == nil && d.tracer == nil && d.logger == nil {
		return next
	}
	return func(ctx *Context) (any, error) {
		started := time.Now()
		var finish func(error)
		if d.tracer != nil {
			spanCtx, tracerFinish := d.tracer.Start(ctx.Request.Ctx(), "mvc:"+controllerName+"/"+actionName)
			ctx.Request = requestWithContext{Request: ctx.Request, ctx: spanCtx}
			finish = tracerFinish
		}
		result, err := next(ctx)
		if finish != nil {
			finish(err)
		}
		resultLabel := "ok"
		if errors.Is(err, ErrHandled) {
			resultLabel = "handled"
		} else if err != nil {
			resultLabel = "error"
		}
		if d.metrics != nil {
			tags := map[string]string{
				"controller": controllerName, "action": actionName,
				"method": ctx.Request.Method(), "result": resultLabel,
			}
			d.metrics.Counter("liongo_mvc_actions_total", 1, tags)
			d.metrics.Histogram("liongo_mvc_action_duration_seconds", time.Since(started).Seconds(), tags)
		}
		if d.logger != nil {
			if err != nil && !errors.Is(err, ErrHandled) {
				d.logger.Error("mvc: action failed", "controller", controllerName, "action", actionName, "err", err.Error())
			} else {
				d.logger.Debug("mvc: action", "controller", controllerName, "action", actionName, "duration", time.Since(started).String())
			}
		}
		return result, err
	}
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

func (d *Dispatcher) render(req api.Request, res api.Response, ctx *Context, result any) {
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
		template := value.Template
		if template == "" {
			template = ctx.Template
		}
		if err := d.view.Render(req, res, template, value.Data); err != nil {
			d.fail(req, res, http.StatusInternalServerError, core.ErrInternal("view render failed", nil))
		}
	case *ViewData:
		template := value.Template
		if template == "" {
			template = ctx.Template
		}
		if err := d.view.Render(req, res, template, value.Data); err != nil {
			d.fail(req, res, http.StatusInternalServerError, core.ErrInternal("view render failed", nil))
		}
	default:
		if err := d.view.Render(req, res, ctx.Template, result); err != nil {
			d.fail(req, res, http.StatusInternalServerError, core.ErrInternal("view render failed", nil))
		}
	}
}

func (d *Dispatcher) fail(req api.Request, res api.Response, status int, err error) {
	locale := ""
	if req != nil {
		locale = req.Lang()
	}
	var validation *ValidationError
	if errors.As(err, &validation) {
		status = http.StatusUnprocessableEntity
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
	} else if validation != nil {
		message = core.TranslateKey(d.lang, locale, "validate.failed", "Validation failed")
	} else if err != nil {
		message = core.ErrorMessage(d.lang, locale, err)
	}
	if validation != nil {
		if renderer, ok := d.view.(view.ErrorDetailRenderer); ok {
			_ = renderer.RenderErrorDetail(req, res, status, message, validation.Fields)
			return
		}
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
	var validation *ValidationError
	if errors.As(err, &validation) {
		return http.StatusUnprocessableEntity
	}
	return core.HTTPStatusOf(err)
}

// trimSuffix removes .json/.html URL suffix.
func trimSuffix(req api.Request, segment string) string {
	suffix := req.UrlSuffix()
	if suffix == "" {
		return segment
	}
	return strings.TrimSuffix(segment, "."+suffix)
}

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
