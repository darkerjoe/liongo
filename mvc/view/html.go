// +----------------------------------------------------------------------
// | darkerjoe [ TheNightGaveMeBlackEyes,ButIUseThemToSearchForLight ]
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Author: darkerjoe <xujoehall@gmail.com> | <gzxuchao@163.com>
// +----------------------------------------------------------------------
// | Description: HTML 视图(html/template + 内置模板函数)
// +----------------------------------------------------------------------

package view

import (
	"bytes"
	"fmt"
	"github.com/darkerjoe/liongo/v8/internal/entry/api"
	"html/template"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"strings"
	"sync"
)

// HTMLOptions HTML 视图配置
type HTMLOptions struct {
	// FS 模板文件系统, 通常为 embed.FS
	FS fs.FS
	// Root 模板根目录, FS 为空时以 Root 作为本地目录
	Root string
	// Layout 布局模板, 相对 Root, 如 "layout.html"; 为空则不使用布局
	Layout string
	// Debug 为 true 时每次渲染重新解析模板
	Debug bool
	// FuncMap 自定义模板函数, 同名时覆盖内置函数
	FuncMap template.FuncMap
	// ContentType 默认 text/html; charset=utf-8
	ContentType string
}

// HTML HTML 视图
type HTML struct {
	opts HTMLOptions
	mu   sync.RWMutex
	tpls map[string]*template.Template
}

// NewHTML 创建 HTML 视图
func NewHTML(opts HTMLOptions) (*HTML, error) {
	if opts.FS == nil && opts.Root == "" {
		return nil, fmt.Errorf("view: HTMLOptions.FS or Root is required")
	}
	if opts.ContentType == "" {
		opts.ContentType = "text/html; charset=utf-8"
	}
	return &HTML{opts: opts, tpls: make(map[string]*template.Template)}, nil
}

// Render 渲染模板
func (h *HTML) Render(req api.Request, res api.Response, name string, data any) error {
	body, err := h.render(name, data)
	if err != nil {
		return err
	}
	return write(res, 200, h.opts.ContentType, body)
}

// RenderError 渲染错误页, 找不到模板时回退纯文本
func (h *HTML) RenderError(req api.Request, res api.Response, status int, message string) error {
	if message == "" {
		message = statusMessage(status)
	}
	for _, name := range []string{fmt.Sprintf("error/%d", status), "error/error"} {
		if body, err := h.render(name, map[string]any{"Status": status, "Message": message}); err == nil {
			return write(res, status, h.opts.ContentType, body)
		}
	}
	return write(res, status, "text/plain; charset=utf-8", fmt.Sprintf("%d %s", status, message))
}

func (h *HTML) render(name string, data any) (string, error) {
	file := name
	if !strings.HasSuffix(file, ".html") {
		file += ".html"
	}
	if !h.opts.Debug {
		h.mu.RLock()
		tpl := h.tpls[file]
		h.mu.RUnlock()
		if tpl != nil {
			return h.execute(tpl, data)
		}
	}

	tpl, err := h.parse(file)
	if err != nil {
		return "", err
	}
	if !h.opts.Debug {
		h.mu.Lock()
		h.tpls[file] = tpl
		h.mu.Unlock()
	}
	return h.execute(tpl, data)
}

func (h *HTML) parse(file string) (*template.Template, error) {
	funcs := MergeFuncMap(h.opts.FuncMap)
	root := h.opts.FS
	if root == nil {
		root = os.DirFS(h.opts.Root)
	} else if h.opts.Root != "" {
		sub, err := fs.Sub(root, h.opts.Root)
		if err != nil {
			return nil, fmt.Errorf("view: sub fs %q: %w", h.opts.Root, err)
		}
		root = sub
	}
	readFile := func(name string) (string, error) {
		data, err := fs.ReadFile(root, name)
		if err != nil {
			return "", err
		}
		return string(data), nil
	}

	var tpl *template.Template
	if h.opts.Layout != "" {
		layoutName := path.Base(h.opts.Layout)
		layout, err := readFile(h.opts.Layout)
		if err != nil {
			return nil, fmt.Errorf("view: load layout %q: %w", h.opts.Layout, err)
		}
		page, err := readFile(file)
		if err != nil {
			return nil, fmt.Errorf("view: load template %q: %w", file, err)
		}
		tpl, err = template.New(layoutName).Funcs(funcs).Parse(layout)
		if err != nil {
			return nil, fmt.Errorf("view: parse layout %q: %w", h.opts.Layout, err)
		}
		if _, err := tpl.Parse(page); err != nil {
			return nil, fmt.Errorf("view: parse template %q: %w", file, err)
		}
	} else {
		page, err := readFile(file)
		if err != nil {
			return nil, fmt.Errorf("view: load template %q: %w", file, err)
		}
		tpl, err = template.New(filepath.Base(file)).Funcs(funcs).Parse(page)
		if err != nil {
			return nil, fmt.Errorf("view: parse template %q: %w", file, err)
		}
	}
	return tpl, nil
}

func (h *HTML) execute(tpl *template.Template, data any) (string, error) {
	var buffer bytes.Buffer
	if err := tpl.Execute(&buffer, data); err != nil {
		return "", fmt.Errorf("view: execute template: %w", err)
	}
	return buffer.String(), nil
}
