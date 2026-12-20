// +----------------------------------------------------------------------
// | darkerjoe [ TheNightGaveMeBlackEyes,ButIUseThemToSearchForLight ]
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Author: darkerjoe <xujoehall@gmail.com> | <gzxuchao@163.com>
// +----------------------------------------------------------------------
// | Description: 应用运行时与组件容器
// +----------------------------------------------------------------------
package liongo

import (
	"context"
	"fmt"
	"github.com/darkerjoe/liongo/v8/internal/entry/api"
	"strings"
	"sync"

	"github.com/darkerjoe/liongo/v8/core"
	cfgpkg "github.com/darkerjoe/liongo/v8/internal/config"
	"github.com/darkerjoe/liongo/v8/internal/dispatch"
	entrycli "github.com/darkerjoe/liongo/v8/internal/entry/cli"
	"github.com/darkerjoe/liongo/v8/internal/route"
	mcpregistry "github.com/darkerjoe/liongo/v8/mcp/server/registry"
)

// Runtime 配置 + 组件容器；P0 只懒加载 logger/lang。
type Runtime struct {
	opts          Options
	config        *core.Config
	appComponents cfgpkg.AppComponents
	app           *App

	mu           sync.Mutex
	loggers      map[string]core.Logger
	ownedLoggers map[string]bool
	langs        map[string]core.Lang
	dbs          map[string]core.Db
	caches       map[string]core.Cache
	validates    map[string]core.Validate
	notifiers    map[string]core.Notifier
	filesystems  map[string]core.FileSystem
	closed       bool
}

// Bootstrap 加载配置、准备路由并创建 App。
func Bootstrap(opts Options) (*Runtime, error) {
	loaded, err := cfgpkg.Load(cfgpkg.Options{
		RootDir:   opts.RootDir,
		ConfigDir: opts.ConfigDir,
		Config:    opts.Config,
		Strict:    opts.StrictConfig,
	})
	if err != nil {
		return nil, err
	}
	if err := applyAppConfig(&opts, loaded.App); err != nil {
		return nil, err
	}

	runtime := &Runtime{
		config:        loaded.Config,
		appComponents: loaded.App.Components,
		loggers:       make(map[string]core.Logger),
		ownedLoggers:  make(map[string]bool),
		langs:         make(map[string]core.Lang),
		dbs:           make(map[string]core.Db),
		caches:        make(map[string]core.Cache),
		validates:     make(map[string]core.Validate),
		notifiers:     make(map[string]core.Notifier),
		filesystems:   make(map[string]core.FileSystem),
	}
	if opts.Logger == nil {
		opts.Logger, err = runtime.resolveLogger("")
		if err != nil {
			return nil, err
		}
	}
	if opts.Lang == nil {
		opts.Lang, err = runtime.resolveLang("")
		if err != nil {
			return nil, err
		}
	}

	if err := opts.normalize(); err != nil {
		return nil, err
	}
	runtime.opts = opts

	app := &App{
		opts: opts, runtime: runtime, dispatcher: opts.Dispatcher,
		commands: entrycli.NewRegistry(), routes: route.New(), mcpRegistry: mcpregistry.NewRegistry(),
	}
	if app.dispatcher == nil {
		app.dispatcher = dispatch.New()
	}
	if err := app.RegisterBindings(opts.Bindings); err != nil {
		return nil, err
	}
	app.handler = app.build()
	runtime.app = app
	return runtime, nil
}

// App 返回装配后的应用。
func (r *Runtime) App() *App {
	if r == nil {
		return nil
	}
	return r.app
}

// Config 返回合并后的配置。
func (r *Runtime) Config() *core.Config {
	if r == nil {
		return nil
	}
	return r.config
}

// Close 关闭由配置创建的组件。
func (r *Runtime) Close() error {
	if r == nil {
		return nil
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.closed {
		return nil
	}
	r.closed = true
	var firstErr error
	for _, db := range r.dbs {
		if db == nil {
			continue
		}
		if err := db.Close(); err != nil && firstErr == nil {
			firstErr = err
		}
	}
	for name, logger := range r.loggers {
		if !r.ownedLoggers[name] || logger == nil {
			continue
		}
		if err := logger.Close(); err != nil && firstErr == nil {
			firstErr = err
		}
	}
	for _, notifier := range r.notifiers {
		if closer, ok := notifier.(interface{ Close() error }); ok {
			if err := closer.Close(); err != nil && firstErr == nil {
				firstErr = err
			}
		}
	}
	return firstErr
}

// Config 返回解析后的配置。
func (a *App) Config() *core.Config {
	if a == nil || a.runtime == nil {
		return nil
	}
	return a.runtime.Config()
}

// Runtime 返回组件容器。
func (a *App) Runtime() *Runtime {
	if a == nil {
		return nil
	}
	return a.runtime
}

// Close 关闭应用持有的组件。
func (a *App) Close() error {
	if a == nil || a.runtime == nil {
		return nil
	}
	return a.runtime.Close()
}

// DB 按名称获取数据库；name 为空时使用 app.components.db。
func (r *Runtime) DB(name string) (core.Db, error) {
	if name == "" {
		name = defaultComponent(r.appComponents.DB)
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	if db, ok := r.dbs[name]; ok {
		return db, nil
	}
	cfg, driver, err := r.componentConfig("db", name)
	if err != nil {
		return nil, err
	}
	if cfg == nil {
		return nil, fmt.Errorf("config: db.%s is not configured", name)
	}
	db, err := core.NewDb(driver, cfg)
	if err != nil {
		return nil, fmt.Errorf("config: db.%s: %w", name, err)
	}
	r.dbs[name] = db
	return db, nil
}

// Cache 按名称获取缓存；name 为空时使用 app.components.cache。
func (r *Runtime) Cache(name string) (core.Cache, error) {
	if name == "" {
		name = defaultComponent(r.appComponents.Cache)
	}
	r.mu.Lock()
	if cache, ok := r.caches[name]; ok {
		r.mu.Unlock()
		return cache, nil
	}
	r.mu.Unlock()

	cfg, driver, err := r.componentConfig("cache", name)
	if err != nil {
		return nil, err
	}
	if cfg == nil {
		return nil, fmt.Errorf("config: cache.%s is not configured", name)
	}
	// 文件缓存需要 FileSystem；在构造前注入，避免 cache 工厂依赖 Runtime。
	if fsName, ok := cfg["filesystem"].(string); ok && fsName != "" {
		filesystem, err := r.FileSystem(fsName)
		if err != nil {
			return nil, fmt.Errorf("config: cache.%s: %w", name, err)
		}
		cfg["__filesystem"] = filesystem
	}
	cache, err := core.NewCache(driver, cfg)
	if err != nil {
		return nil, fmt.Errorf("config: cache.%s: %w", name, err)
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	if existing, ok := r.caches[name]; ok {
		return existing, nil
	}
	r.caches[name] = cache
	return cache, nil
}

// Session 按请求创建会话；name 为空时使用 app.components.session。
func (r *Runtime) Session(name string, req api.Request) (core.Session, error) {
	if name == "" {
		name = defaultComponent(r.appComponents.Session)
	}
	cfg, driver, err := r.componentConfig("session", name)
	if err != nil {
		return nil, err
	}
	if cfg == nil {
		return nil, fmt.Errorf("config: session.%s is not configured", name)
	}
	session, err := api.NewSession(driver, req, cfg)
	if err != nil {
		return nil, fmt.Errorf("config: session.%s: %w", name, err)
	}
	return session, nil
}

// Validate 按名称获取验证器；name 为空时使用 app.components.validate。
func (r *Runtime) Validate(name string) (core.Validate, error) {
	if name == "" {
		name = defaultComponent(r.appComponents.Validate)
	}
	cfg, driver, err := r.componentConfig("validate", name)
	if err != nil {
		return nil, err
	}
	if cfg == nil {
		return nil, fmt.Errorf("config: validate.%s is not configured", name)
	}
	if ref, ok := cfg["lang"].(string); ok && ref != "" {
		lang, err := r.resolveLang(ref)
		if err != nil {
			return nil, err
		}
		cfg["lang"] = lang
	}
	validator, err := core.NewValidate(driver, cfg)
	if err != nil {
		return nil, fmt.Errorf("config: validate.%s: %w", name, err)
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	if existing, ok := r.validates[name]; ok {
		return existing, nil
	}
	r.validates[name] = validator
	return validator, nil
}

// FileSystem 按名称获取文件系统；name 为空时使用 app.components.filesystem。
func (r *Runtime) FileSystem(name string) (core.FileSystem, error) {
	if r.opts.FileSystem != nil {
		return r.opts.FileSystem, nil
	}
	if name == "" {
		name = defaultComponent(r.appComponents.FileSystem)
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	if filesystem, ok := r.filesystems[name]; ok {
		return filesystem, nil
	}
	cfg, driver, err := r.componentConfig("filesystem", name)
	if err != nil {
		return nil, err
	}
	if cfg == nil {
		return nil, fmt.Errorf("config: filesystem.%s is not configured", name)
	}
	filesystem, err := core.NewFileSystem(driver, cfg)
	if err != nil {
		return nil, fmt.Errorf("config: filesystem.%s: %w", name, err)
	}
	if limiter, ok := filesystem.(core.UploadLimiter); ok && limiter.MaxUploadSize() > 0 {
		bodyMax := r.opts.MaxBodySize
		if bodyMax == 0 {
			bodyMax = 1 << 20
		}
		if bodyMax < limiter.MaxUploadSize()+(1<<20) {
			return nil, fmt.Errorf(
				"config: filesystem.%s max_upload_size %d exceeds server.max_body_size %d (need at least +1MB)",
				name, limiter.MaxUploadSize(), bodyMax,
			)
		}
	}
	r.filesystems[name] = filesystem
	return filesystem, nil
}

// Notifier 按名称获取通知渠道；name 为空时使用 app.components.notifier。
func (r *Runtime) Notifier(name string) (core.Notifier, error) {
	if name == "" {
		name = defaultComponent(r.appComponents.Notifier)
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	if notifier, ok := r.notifiers[name]; ok {
		return notifier, nil
	}
	cfg, driver, err := r.componentConfig("notifier", name)
	if err != nil {
		return nil, err
	}
	if cfg == nil {
		return nil, fmt.Errorf("config: notifier.%s is not configured", name)
	}
	notifier, err := core.NewNotifier(driver, cfg)
	if err != nil {
		return nil, fmt.Errorf("config: notifier.%s: %w", name, err)
	}
	r.notifiers[name] = notifier
	return notifier, nil
}

func (r *Runtime) resolveLogger(name string) (core.Logger, error) {
	if name == "" {
		name = defaultComponent(r.appComponents.Logger)
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	if logger, ok := r.loggers[name]; ok {
		return logger, nil
	}
	cfg, driver, err := r.componentConfig("logger", name)
	if err != nil {
		return nil, err
	}
	if cfg == nil {
		return nil, nil
	}
	logger, err := core.NewLogger(driver, context.Background(), cfg)
	if err != nil {
		return nil, fmt.Errorf("config: logger.%s: %w", name, err)
	}
	r.loggers[name] = logger
	r.ownedLoggers[name] = true
	return logger, nil
}

func (r *Runtime) resolveLang(name string) (core.Lang, error) {
	if name == "" {
		name = defaultComponent(r.appComponents.Lang)
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	if lang, ok := r.langs[name]; ok {
		return lang, nil
	}
	cfg, driver, err := r.componentConfig("lang", name)
	if err != nil {
		return nil, err
	}
	if cfg == nil {
		lang, err := core.NewLang("texter", nil)
		if err != nil {
			return nil, nil
		}
		r.langs[name] = lang
		return lang, nil
	}
	lang, err := core.NewLang(driver, cfg)
	if err != nil {
		return nil, fmt.Errorf("config: lang.%s: %w", name, err)
	}
	r.langs[name] = lang
	return lang, nil
}

func (r *Runtime) componentConfig(kind, name string) (map[string]any, string, error) {
	if r.config == nil {
		return nil, "", nil
	}
	raw := r.config.Get(kind+"."+name, nil)
	if raw == nil {
		return nil, "", nil
	}
	cfg, ok := raw.(map[string]any)
	if !ok {
		return nil, "", fmt.Errorf("config: %s.%s must be an object", kind, name)
	}
	driver, _ := cfg["driver"].(string)
	if driver == "" {
		driver, _ = cfg["type"].(string)
	}
	if strings.TrimSpace(driver) == "" {
		return nil, "", fmt.Errorf("config: %s.%s.driver is required", kind, name)
	}
	copied := make(map[string]any, len(cfg))
	for key, value := range cfg {
		if key != "driver" {
			copied[key] = value
		}
	}
	return copied, driver, nil
}

func defaultComponent(name string) string {
	if strings.TrimSpace(name) == "" {
		return "default"
	}
	return name
}
