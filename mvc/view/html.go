// +----------------------------------------------------------------------
// | darkerjoe [ TheNightGaveMeBlackEyes,ButIUseThemToSearchForLight ]
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Author: darkerjoe <xujoehall@gmail.com> | <gzxuchao@163.com>
// +----------------------------------------------------------------------
// | Description: HTML view with template cache, default directory and validation
// +----------------------------------------------------------------------
package view

import (
	"bytes"
	"fmt"
	"html/template"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"strings"
	"sync"

	"github.com/darkerjoe/liongo/internal/entry/api"
)

// HTMLOptions HTML view options.
type HTMLOptions struct {
	// FS is the template filesystem, usually embed.FS.
	FS fs.FS
	// Root is the template root directory. When FS is nil Root is a local dir.
	Root string
	// DefaultDir is tried first for templates with no matching file in Root.
	// Example: DefaultDir "pages" resolves "order/list" to
	// "pages/order/list.html" before "order/list.html".
	DefaultDir string
	// DefaultTemplate is rendered when Render receives an empty template name.
	DefaultTemplate string
	// Layout is the layout template relative to Root, such as "layout.html".
	Layout string
	// Debug reparses templates on every render.
	Debug bool
	// FuncMap adds or overrides template functions.
	FuncMap template.FuncMap
	// ContentType defaults to text/html; charset=utf-8.
	ContentType string
}

// HTML HTML view.
type HTML struct {
	opts HTMLOptions
	mu   sync.RWMutex
	tpls map[string]*template.Template
}

// NewHTML creates an HTML view.
func NewHTML(opts HTMLOptions) (*HTML, error) {
	if opts.FS == nil && opts.Root == "" {
		return nil, fmt.Errorf("view: HTMLOptions.FS or Root is required")
	}
	opts.DefaultDir = strings.Trim(opts.DefaultDir, "/")
	if opts.ContentType == "" {
		opts.ContentType = "text/html; charset=utf-8"
	}
	return &HTML{opts: opts, tpls: make(map[string]*template.Template)}, nil
}

// Render renders a template. An empty name is rejected; callers should resolve
// a default template from the controller/action when needed.
func (h *HTML) Render(req api.Request, res api.Response, name string, data any) error {
	if strings.TrimSpace(name) == "" {
		name = h.opts.DefaultTemplate
	}
	if strings.TrimSpace(name) == "" {
		return fmt.Errorf("view: template name is empty")
	}
	body, err := h.render(name, data)
	if err != nil {
		return err
	}
	return write(res, 200, h.opts.ContentType, body)
}

// RenderError renders an error template, falling back to plain text.
func (h *HTML) RenderError(req api.Request, res api.Response, status int, message string) error {
	return h.RenderErrorDetail(req, res, status, message, nil)
}

// RenderErrorDetail renders an error template with optional structured details.
func (h *HTML) RenderErrorDetail(req api.Request, res api.Response, status int, message string, details any) error {
	if message == "" {
		message = statusMessage(status)
	}
	data := map[string]any{"Status": status, "Message": message, "Details": details}
	for _, name := range []string{fmt.Sprintf("error/%d", status), "error/error"} {
		if body, err := h.render(name, data); err == nil {
			return write(res, status, h.opts.ContentType, body)
		}
	}
	return write(res, status, "text/plain; charset=utf-8", fmt.Sprintf("%d %s", status, message))
}

// Validate preloads and parses all templates. It should be called during
// application startup so template errors fail fast instead of at request time.
func (h *HTML) Validate() error {
	root, err := h.rootFS()
	if err != nil {
		return err
	}
	var files []string
	err = fs.WalkDir(root, ".", func(name string, entry fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		if entry.IsDir() {
			return nil
		}
		if !strings.HasSuffix(strings.ToLower(name), ".html") {
			return nil
		}
		if h.opts.Layout != "" && name == h.opts.Layout {
			return nil
		}
		files = append(files, name)
		return nil
	})
	if err != nil {
		return fmt.Errorf("view: walk templates: %w", err)
	}
	for _, file := range files {
		if _, err := h.parse(file); err != nil {
			return fmt.Errorf("view: validate %s: %w", file, err)
		}
	}
	return nil
}

func (h *HTML) rootFS() (fs.FS, error) {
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
	return root, nil
}

func (h *HTML) resolveName(name string) (string, error) {
	root, err := h.rootFS()
	if err != nil {
		return "", err
	}
	file := name
	if !strings.HasSuffix(strings.ToLower(file), ".html") {
		file += ".html"
	}
	if h.opts.DefaultDir != "" {
		candidate := path.Join(h.opts.DefaultDir, file)
		if _, err := fs.Stat(root, candidate); err == nil {
			return candidate, nil
		}
	}
	if _, err := fs.Stat(root, file); err == nil {
		return file, nil
	}
	if h.opts.DefaultDir != "" {
		return path.Join(h.opts.DefaultDir, file), nil
	}
	return file, nil
}

func (h *HTML) render(name string, data any) (string, error) {
	file, err := h.resolveName(name)
	if err != nil {
		return "", err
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
	root, err := h.rootFS()
	if err != nil {
		return nil, err
	}
	funcs := MergeFuncMap(h.opts.FuncMap)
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
