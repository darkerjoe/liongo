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
	"net/http"
	"strings"
	"sync"

	"github.com/darkerjoe/liongo/core"
	cfgpkg "github.com/darkerjoe/liongo/internal/config"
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
	closed       bool
}

// Bootstrap 加载配置、准备路由并创建 App。
func Bootstrap(opts Options) (*Runtime, error) {
	loaded, err := cfgpkg.Load(cfgpkg.Options{
		RootDir:   opts.RootDir,
		ConfigDir: opts.ConfigDir,
		Config:    opts.Config,
	})
	if err != nil {
		return nil, err
	}
	if err := applyAppConfig(&opts, loaded.App); err != nil {
		return nil, err
	}

	table, err := prepareRouteTable(&opts, loaded.Routes)
	if err != nil {
		return nil, err
	}
	opts.Table = table

	runtime := &Runtime{
		config:        loaded.Config,
		appComponents: loaded.App.Components,
		loggers:       make(map[string]core.Logger),
		ownedLoggers:  make(map[string]bool),
		langs:         make(map[string]core.Lang),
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

	app := &App{opts: opts, runtime: runtime}
	app.handler = app.build()
	app.srv = &http.Server{
		Addr:         opts.Addr,
		Handler:      app.handler,
		ReadTimeout:  opts.ReadTimeout,
		WriteTimeout: opts.WriteTimeout,
		IdleTimeout:  opts.IdleTimeout,
	}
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
	for name, logger := range r.loggers {
		if !r.ownedLoggers[name] || logger == nil {
			continue
		}
		if err := logger.Close(); err != nil && firstErr == nil {
			firstErr = err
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
