// +----------------------------------------------------------------------
// | darkerjoe [ TheNightGaveMeBlackEyes,ButIUseThemToSearchForLight ]
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Author: darkerjoe <xujoehall@gmail.com> | <gzxuchao@163.com>
// +----------------------------------------------------------------------
// | Description: MCP Tool/Resource/Prompt 注册入口
// +----------------------------------------------------------------------
package liongo

import (
	"errors"
	"fmt"

	"github.com/darkerjoe/liongo/v8/core"
	coremcp "github.com/darkerjoe/liongo/v8/mcp"
)

// RegisterTool exposes an Action as an MCP Tool and registers its Route.
func (a *App) RegisterTool(tool coremcp.Tool) error {
	if a == nil || a.mcpRegistry == nil {
		return errors.New("liongo: mcp registry is nil")
	}
	if err := a.mcpRegistry.RegisterTool(tool); err != nil {
		return err
	}
	if err := a.RegisterRoute(&core.RouteSpec{
		RouteName:   "mcp:tool:" + tool.Name,
		ActionName:  tool.Action,
		Protocols:   []string{"mcp"},
		Operations:  []string{tool.Name},
		Target:      tool.Name,
		RouteGuards: tool.Guards,
	}); err != nil {
		return fmt.Errorf("liongo: register mcp tool route: %w", err)
	}
	a.MCPNotify("notifications/tools/list_changed", nil)
	return nil
}

// RegisterResource registers an MCP Resource.
func (a *App) RegisterResource(resource coremcp.Resource) error {
	if a == nil || a.mcpRegistry == nil {
		return errors.New("liongo: mcp registry is nil")
	}
	if err := a.mcpRegistry.RegisterResource(resource); err != nil {
		return err
	}
	if err := a.RegisterRoute(&core.RouteSpec{
		RouteName:  "mcp:resource:" + resource.URI,
		ActionName: resource.Action,
		Protocols:  []string{"mcp"},
		Operations: []string{"resource:" + resource.URI},
		Target:     resource.URI,
	}); err != nil {
		return err
	}
	a.MCPNotify("notifications/resources/list_changed", nil)
	return nil
}

// RegisterPrompt registers an MCP Prompt.
func (a *App) RegisterPrompt(prompt coremcp.Prompt) error {
	if a == nil || a.mcpRegistry == nil {
		return errors.New("liongo: mcp registry is nil")
	}
	if err := a.mcpRegistry.RegisterPrompt(prompt); err != nil {
		return err
	}
	a.MCPNotify("notifications/prompts/list_changed", nil)
	return nil
}

// MCPTools returns registered tools.
func (a *App) MCPTools() []coremcp.Tool {
	if a == nil || a.mcpRegistry == nil {
		return nil
	}
	return a.mcpRegistry.Tools()
}

// MCPResources returns registered resources.
func (a *App) MCPResources() []coremcp.Resource {
	if a == nil || a.mcpRegistry == nil {
		return nil
	}
	return a.mcpRegistry.Resources()
}

// MCPPrompts returns registered prompts.
func (a *App) MCPPrompts() []coremcp.Prompt {
	if a == nil || a.mcpRegistry == nil {
		return nil
	}
	return a.mcpRegistry.Prompts()
}

// SetMCPNotifier binds the active MCP server notification publisher.
func (a *App) SetMCPNotifier(notify func(string, any)) {
	a.mcpNotifyMu.Lock()
	a.mcpNotify = notify
	a.mcpNotifyMu.Unlock()
}

// MCPNotify publishes a JSON-RPC notification to connected MCP clients.
func (a *App) MCPNotify(method string, params any) {
	a.mcpNotifyMu.RLock()
	notify := a.mcpNotify
	a.mcpNotifyMu.RUnlock()
	if notify != nil {
		notify(method, params)
	}
}
