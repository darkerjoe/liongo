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
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/darkerjoe/liongo/core"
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
}

// AppServer 应用/HTTP 服务配置。
type AppServer struct {
	Addr            string `json:"addr"`
	ReadTimeout     string `json:"read_timeout"`
	WriteTimeout    string `json:"write_timeout"`
	IdleTimeout     string `json:"idle_timeout"`
	ShutdownTimeout string `json:"shutdown_timeout"`
}

// AppComponents 组件实例名。
type AppComponents struct {
	Request  string `json:"request"`
	Response string `json:"response"`
	Router   string `json:"router"`
	Logger   string `json:"logger"`
	Lang     string `json:"lang"`
	DB       string `json:"db"`
	Cache    string `json:"cache"`
	Session  string `json:"session"`
	Validate string `json:"validate"`
	Notifier string `json:"notifier"`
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
			if err := decodeInto(raw, &result.App); err != nil {
				return nil, fmt.Errorf("config: app: %w", err)
			}
		}
		if raw := opts.Config.Top("routes"); raw != nil {
			if err := decodeInto(raw, &result.Routes); err != nil {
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
		merged[name] = obj
		result.Files = append(result.Files, path)

		switch name {
		case "app":
			if err := json.Unmarshal(data, &result.App); err != nil {
				return nil, fmt.Errorf("config: parse %q: %w", path, err)
			}
		case "routes":
			if err := json.Unmarshal(data, &result.Routes); err != nil {
				return nil, fmt.Errorf("config: parse %q: %w", path, err)
			}
		}
	}

	result.Config.Set(merged)
	return result, nil
}

func decodeInto(src, dst any) error {
	data, err := json.Marshal(src)
	if err != nil {
		return err
	}
	return json.Unmarshal(data, dst)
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
