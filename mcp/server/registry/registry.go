// +----------------------------------------------------------------------
// | darkerjoe [ TheNightGaveMeBlackEyes,ButIUseThemToSearchForLight ]
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Author: darkerjoe <xujoehall@gmail.com> | <gzxuchao@163.com>
// +----------------------------------------------------------------------
// | Description: MCP Tool/Resource/Prompt 注册表
// +----------------------------------------------------------------------
package registry

import (
	"encoding/json"
	"errors"
	"fmt"
	"sort"
	"sync"

	coremcp "github.com/darkerjoe/liongo/v8/mcp"
)

type Registry struct {
	mu        sync.RWMutex
	tools     map[string]coremcp.Tool
	resources map[string]coremcp.Resource
	prompts   map[string]coremcp.Prompt
}

func NewRegistry() *Registry {
	return &Registry{
		tools: make(map[string]coremcp.Tool), resources: make(map[string]coremcp.Resource),
		prompts: make(map[string]coremcp.Prompt),
	}
}

func (r *Registry) RegisterTool(tool coremcp.Tool) error {
	if tool.Name == "" || tool.Action == "" {
		return errors.New("mcp: tool name and action are required")
	}
	if len(tool.InputSchema) > 0 && !json.Valid(tool.InputSchema) {
		return errors.New("mcp: tool input schema is not valid JSON")
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	if _, exists := r.tools[tool.Name]; exists {
		return fmt.Errorf("mcp: tool %q already registered", tool.Name)
	}
	r.tools[tool.Name] = tool
	return nil
}

func (r *Registry) RegisterResource(resource coremcp.Resource) error {
	if resource.URI == "" || resource.Action == "" {
		return errors.New("mcp: resource uri and action are required")
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	if _, exists := r.resources[resource.URI]; exists {
		return fmt.Errorf("mcp: resource %q already registered", resource.URI)
	}
	r.resources[resource.URI] = resource
	return nil
}

func (r *Registry) RegisterPrompt(prompt coremcp.Prompt) error {
	if prompt.Name == "" || prompt.Template == "" {
		return errors.New("mcp: prompt name and template are required")
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	if _, exists := r.prompts[prompt.Name]; exists {
		return fmt.Errorf("mcp: prompt %q already registered", prompt.Name)
	}
	r.prompts[prompt.Name] = prompt
	return nil
}

func (r *Registry) Tool(name string) (coremcp.Tool, bool) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	tool, ok := r.tools[name]
	return tool, ok
}

func (r *Registry) Tools() []coremcp.Tool {
	r.mu.RLock()
	defer r.mu.RUnlock()
	out := make([]coremcp.Tool, 0, len(r.tools))
	for _, tool := range r.tools {
		out = append(out, tool)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Name < out[j].Name })
	return out
}

func (r *Registry) Resources() []coremcp.Resource {
	r.mu.RLock()
	defer r.mu.RUnlock()
	out := make([]coremcp.Resource, 0, len(r.resources))
	for _, resource := range r.resources {
		out = append(out, resource)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].URI < out[j].URI })
	return out
}

func (r *Registry) Prompts() []coremcp.Prompt {
	r.mu.RLock()
	defer r.mu.RUnlock()
	out := make([]coremcp.Prompt, 0, len(r.prompts))
	for _, prompt := range r.prompts {
		out = append(out, prompt)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Name < out[j].Name })
	return out
}
