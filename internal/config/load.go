// +----------------------------------------------------------------------
// | darkerjoe [ TheNightGaveMeBlackEyes,ButIUseThemToSearchForLight ]
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Author: darkerjoe <xujoehall@gmail.com> | <gzxuchao@163.com>
// +----------------------------------------------------------------------
// | Description: 集中配置加载器
// +----------------------------------------------------------------------
package config

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/darkerjoe/liongo/v8/core"
)

// Options 加载参数。
type Options struct {
	// RootDir 项目根目录；空=LIONGO_ROOT 或 os.Getwd()
	RootDir string
	// ConfigDir 配置目录；空=<RootDir>/configs；"-"=禁用
	ConfigDir string
	// Config 预加载配置；非空时直接使用，不再读文件
	Config *core.Config
	// Env 环境变量读取函数；默认 os.Getenv
	Env func(string) string
	// Strict 严格模式：未知配置文件和 app/routes 未知字段报错
	Strict bool
}

// Result 加载结果。
type Result struct {
	Config    *core.Config
	RootDir   string
	ConfigDir string
	Files     []string
	App       AppConfig
	Routes    RoutesFile
}

// AppConfig configs/app.json 的类型化视图。
type AppConfig struct {
	Server     AppServer     `json:"server"`
	Components AppComponents `json:"components"`
	Middleware []string      `json:"middleware"`
	Fallback   string        `json:"fallback"`
}

// AppServer 应用/HTTP 服务配置。
type AppServer struct {
	Addr            string `json:"addr"`
	MaxBodySize     int64  `json:"max_body_size"`
	ReadTimeout     string `json:"read_timeout"`
	WriteTimeout    string `json:"write_timeout"`
	IdleTimeout     string `json:"idle_timeout"`
	ShutdownTimeout string `json:"shutdown_timeout"`
}

// AppComponents 组件实例名。
type AppComponents struct {
	Request    string `json:"request"`
	Response   string `json:"response"`
	Router     string `json:"router"`
	Logger     string `json:"logger"`
	Lang       string `json:"lang"`
	DB         string `json:"db"`
	Cache      string `json:"cache"`
	Session    string `json:"session"`
	Validate   string `json:"validate"`
	Notifier   string `json:"notifier"`
	FileSystem string `json:"filesystem"`
}

var componentFiles = []string{
	"app",
	"routes",
	"db",
	"cache",
	"cookie",
	"logger",
	"lang",
	"session",
	"validate",
	"notifier",
	"filesystem",
}

// Load 读取配置目录并返回合并后的配置。
func Load(opts Options) (*Result, error) {
	root, err := resolveRoot(opts)
	if err != nil {
		return nil, err
	}
	if opts.Config != nil {
		result := &Result{Config: opts.Config, RootDir: root}
		if raw := opts.Config.Top("app"); raw != nil {
			if err := decodeInto(raw, &result.App, opts.Strict); err != nil {
				return nil, fmt.Errorf("config: app: %w", err)
			}
		}
		if raw := opts.Config.Top("routes"); raw != nil {
			if err := decodeInto(raw, &result.Routes, opts.Strict); err != nil {
				return nil, fmt.Errorf("config: routes: %w", err)
			}
		}
		return result, nil
	}
	configDir, enabled, explicit, err := resolveConfigDir(root, opts.ConfigDir)
	if err != nil {
		return nil, err
	}

	result := &Result{
		Config:    &core.Config{},
		RootDir:   root,
		ConfigDir: configDir,
	}
	if !enabled {
		return result, nil
	}

	info, err := os.Stat(configDir)
	if err != nil {
		if os.IsNotExist(err) {
			if explicit {
				return nil, fmt.Errorf("config: directory %q not found", configDir)
			}
			result.ConfigDir = ""
			return result, nil
		}
		return nil, fmt.Errorf("config: stat %q: %w", configDir, err)
	}
	if !info.IsDir() {
		return nil, fmt.Errorf("config: %q is not a directory", configDir)
	}

	envFile, err := loadDotEnv(configDir)
	if err != nil {
		return nil, err
	}
	lookup := func(key string) (string, bool) {
		if value, ok := lookupEnv(opts, key); ok {
			return value, true
		}
		value, ok := envFile[key]
		return value, ok
	}

	if opts.Strict {
		unknown, err := unknownConfigFiles(configDir)
		if err != nil {
			return nil, err
		}
		if len(unknown) > 0 {
			return nil, fmt.Errorf("config: unknown config files in %q: %s", configDir, strings.Join(unknown, ", "))
		}
	}

	merged := map[string]any{}
	for _, name := range componentFiles {
		path := filepath.Join(configDir, name+".json")
		data, err := os.ReadFile(path)
		if err != nil {
			if os.IsNotExist(err) {
				continue
			}
			return nil, fmt.Errorf("config: read %q: %w", path, err)
		}
		obj := map[string]any{}
		if err := json.Unmarshal(data, &obj); err != nil {
			return nil, fmt.Errorf("config: parse %q: %w", path, err)
		}
		expanded, err := expandValue(obj, lookup, name)
		if err != nil {
			return nil, fmt.Errorf("config: %q: %w", path, err)
		}
		obj = expanded.(map[string]any)
		merged[name] = obj
		result.Files = append(result.Files, path)

		switch name {
		case "app":
			if err := decodeInto(obj, &result.App, opts.Strict); err != nil {
				return nil, fmt.Errorf("config: parse %q: %w", path, err)
			}
		case "routes":
			if err := decodeInto(obj, &result.Routes, opts.Strict); err != nil {
				return nil, fmt.Errorf("config: parse %q: %w", path, err)
			}
		}
	}

	result.Config.Set(merged)
	return result, nil
}

func decodeInto(src, dst any, strict bool) error {
	data, err := json.Marshal(src)
	if err != nil {
		return err
	}
	decoder := json.NewDecoder(bytes.NewReader(data))
	if strict {
		decoder.DisallowUnknownFields()
	}
	return decoder.Decode(dst)
}

func lookupEnv(opts Options, key string) (string, bool) {
	if opts.Env != nil {
		value := opts.Env(key)
		return value, value != ""
	}
	return os.LookupEnv(key)
}

func unknownConfigFiles(dir string) ([]string, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, fmt.Errorf("config: read directory %q: %w", dir, err)
	}
	known := make(map[string]struct{}, len(componentFiles))
	for _, name := range componentFiles {
		known[name+".json"] = struct{}{}
	}
	var unknown []string
	for _, entry := range entries {
		if entry.IsDir() || !strings.HasSuffix(entry.Name(), ".json") {
			continue
		}
		if _, ok := known[entry.Name()]; ok {
			continue
		}
		unknown = append(unknown, entry.Name())
	}
	return unknown, nil
}

func resolveRoot(opts Options) (string, error) {
	root := strings.TrimSpace(opts.RootDir)
	if root == "" {
		env := opts.Env
		if env == nil {
			env = os.Getenv
		}
		root = strings.TrimSpace(env("LIONGO_ROOT"))
	}
	if root == "" {
		var err error
		root, err = os.Getwd()
		if err != nil {
			return "", fmt.Errorf("config: get working directory: %w", err)
		}
	}
	if !filepath.IsAbs(root) {
		abs, err := filepath.Abs(root)
		if err != nil {
			return "", fmt.Errorf("config: resolve root %q: %w", root, err)
		}
		root = abs
	}
	return filepath.Clean(root), nil
}

func resolveConfigDir(root, dir string) (string, bool, bool, error) {
	if dir == "-" {
		return "", false, true, nil
	}
	explicit := dir != ""
	if dir == "" {
		dir = "configs"
	}
	if !filepath.IsAbs(dir) {
		dir = filepath.Join(root, dir)
	}
	return filepath.Clean(dir), true, explicit, nil
}
