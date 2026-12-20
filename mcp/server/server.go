// +----------------------------------------------------------------------
// | darkerjoe [ TheNightGaveMeBlackEyes,ButIUseThemToSearchForLight ]
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Author: darkerjoe <xujoehall@gmail.com> | <gzxuchao@163.com>
// +----------------------------------------------------------------------
// | Description: MCP Server 方法与 Tool 调用
// +----------------------------------------------------------------------
package server

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/darkerjoe/liongo/v8/core"
	coremcp "github.com/darkerjoe/liongo/v8/mcp"
	"github.com/santhosh-tekuri/jsonschema/v6"
)

const protocolVersion = "2025-06-18"

type Provider interface {
	MCPTools() []coremcp.Tool
	MCPResources() []coremcp.Resource
	MCPPrompts() []coremcp.Prompt
}

type Server struct {
	app         core.Dispatcher
	provider    Provider
	name        string
	version     string
	toolTimeout time.Duration
	mu          sync.Mutex
	schemas     map[string]*jsonschema.Schema
	subMu       sync.Mutex
	subscribers map[chan []byte]struct{}
}

func NewServer(app core.Dispatcher, provider Provider, name, version string) *Server {
	return &Server{
		app: app, provider: provider, name: name, version: version,
		schemas:     make(map[string]*jsonschema.Schema),
		subscribers: make(map[chan []byte]struct{}),
	}
}

// SetToolTimeout limits a single tools/call execution.
func (s *Server) SetToolTimeout(timeout time.Duration) {
	s.toolTimeout = timeout
}

func (s *Server) Handle(ctx context.Context, raw []byte) *rpcResponse {
	var request rpcRequest
	if err := json.Unmarshal(raw, &request); err != nil {
		return errorResponse(nil, codeParseError, "parse error")
	}
	if request.JSONRPC != "2.0" || request.Method == "" {
		return errorResponse(request.ID, codeInvalidRequest, "invalid request")
	}
	if len(request.ID) == 0 {
		// notifications do not receive a response
		return nil
	}
	switch request.Method {
	case "initialize":
		var initializeParams struct {
			ProtocolVersion string `json:"protocolVersion"`
		}
		_ = json.Unmarshal(request.Params, &initializeParams)
		return resultResponse(request.ID, map[string]any{
			"protocolVersion": protocolVersion,
			"capabilities": map[string]any{
				"tools":     map[string]any{"listChanged": false},
				"resources": map[string]any{"listChanged": false},
				"prompts":   map[string]any{"listChanged": false},
			},
			"serverInfo": map[string]any{"name": s.name, "version": s.version},
		})
	case "ping":
		return resultResponse(request.ID, map[string]any{})
	case "tools/list":
		tools := make([]map[string]any, 0, len(s.provider.MCPTools()))
		for _, tool := range s.provider.MCPTools() {
			item := map[string]any{"name": tool.Name, "description": tool.Description}
			if len(tool.InputSchema) > 0 {
				item["inputSchema"] = json.RawMessage(tool.InputSchema)
			}
			if tool.ReadOnly {
				item["annotations"] = map[string]any{"readOnlyHint": true}
			}
			tools = append(tools, item)
		}
		page, next, err := pageItems(tools, request.Params)
		if err != nil {
			return errorResponse(request.ID, codeInvalidParams, err.Error())
		}
		result := map[string]any{"tools": page}
		if next != "" {
			result["nextCursor"] = next
		}
		return resultResponse(request.ID, result)
	case "tools/call":
		return s.callTool(ctx, request.ID, request.Params)
	case "resources/list":
		resources := make([]map[string]any, 0, len(s.provider.MCPResources()))
		for _, resource := range s.provider.MCPResources() {
			resources = append(resources, map[string]any{
				"uri": resource.URI, "name": resource.Name,
				"description": resource.Description, "mimeType": resource.MimeType,
			})
		}
		page, next, err := pageItems(resources, request.Params)
		if err != nil {
			return errorResponse(request.ID, codeInvalidParams, err.Error())
		}
		result := map[string]any{"resources": page}
		if next != "" {
			result["nextCursor"] = next
		}
		return resultResponse(request.ID, result)
	case "resources/read":
		return s.readResource(ctx, request.ID, request.Params)
	case "prompts/list":
		prompts := make([]map[string]any, 0, len(s.provider.MCPPrompts()))
		for _, prompt := range s.provider.MCPPrompts() {
			args := make([]map[string]any, 0, len(prompt.Arguments))
			for _, arg := range prompt.Arguments {
				args = append(args, map[string]any{
					"name": arg.Name, "description": arg.Description, "required": arg.Required,
				})
			}
			prompts = append(prompts, map[string]any{
				"name": prompt.Name, "description": prompt.Description, "arguments": args,
			})
		}
		page, next, err := pageItems(prompts, request.Params)
		if err != nil {
			return errorResponse(request.ID, codeInvalidParams, err.Error())
		}
		result := map[string]any{"prompts": page}
		if next != "" {
			result["nextCursor"] = next
		}
		return resultResponse(request.ID, result)
	case "prompts/get":
		return s.getPrompt(request.ID, request.Params)
	default:
		return errorResponse(request.ID, codeMethodNotFound, "method not found")
	}
}

func (s *Server) callTool(ctx context.Context, id json.RawMessage, params json.RawMessage) *rpcResponse {
	var call struct {
		Name      string         `json:"name"`
		Arguments map[string]any `json:"arguments"`
	}
	if err := json.Unmarshal(params, &call); err != nil || call.Name == "" {
		return errorResponse(id, codeInvalidParams, "invalid tool call")
	}
	var tool coremcp.Tool
	for _, candidate := range s.provider.MCPTools() {
		if candidate.Name == call.Name {
			tool = candidate
			break
		}
	}
	if tool.Name == "" {
		return errorResponse(id, codeInvalidParams, "tool not found")
	}
	if err := s.validate(tool, call.Arguments); err != nil {
		return errorResponse(id, codeInvalidParams, err.Error())
	}
	routeApp, ok := s.app.(core.RouteDispatcher)
	if !ok {
		return errorResponse(id, codeInternalError, "route dispatcher unavailable")
	}
	if s.toolTimeout > 0 {
		var cancel context.CancelFunc
		ctx, cancel = context.WithTimeout(ctx, s.toolTimeout)
		defer cancel()
	}
	reply, err := routeApp.DispatchRoute(ctx, core.RouteRequest{
		Entry: "mcp", Protocol: "mcp", Operation: tool.Name, Target: tool.Name,
		Payload: call.Arguments, Attributes: map[string]any{"mcp.tool": tool.Name},
	})
	if err != nil {
		return resultResponse(id, map[string]any{
			"content": []any{map[string]any{"type": "text", "text": err.Error()}},
			"isError": true,
		})
	}
	if reply.Error != nil {
		return resultResponse(id, map[string]any{
			"content": []any{map[string]any{"type": "text", "text": reply.Error.Error()}},
			"isError": true,
		})
	}
	content, _ := json.Marshal(reply.Data)
	return resultResponse(id, map[string]any{
		"content":           []any{map[string]any{"type": "text", "text": string(content)}},
		"structuredContent": reply.Data,
		"isError":           false,
	})
}

func (s *Server) readResource(ctx context.Context, id json.RawMessage, params json.RawMessage) *rpcResponse {
	var read struct {
		URI string `json:"uri"`
	}
	if err := json.Unmarshal(params, &read); err != nil || read.URI == "" {
		return errorResponse(id, codeInvalidParams, "invalid resource uri")
	}
	for _, resource := range s.provider.MCPResources() {
		if resource.URI != read.URI {
			continue
		}
		routeApp, ok := s.app.(core.RouteDispatcher)
		if !ok {
			return errorResponse(id, codeInternalError, "route dispatcher unavailable")
		}
		reply, err := routeApp.DispatchRoute(ctx, core.RouteRequest{
			Entry: "mcp", Protocol: "mcp", Operation: "resource:" + read.URI, Target: read.URI,
			Attributes: map[string]any{"mcp.resource": read.URI},
		})
		if err != nil {
			return errorResponse(id, codeInternalError, err.Error())
		}
		text, _ := json.Marshal(reply.Data)
		return resultResponse(id, map[string]any{"contents": []any{map[string]any{
			"uri": read.URI, "mimeType": resource.MimeType, "text": string(text),
		}}})
	}
	return errorResponse(id, codeInvalidParams, "resource not found")
}

func (s *Server) getPrompt(id json.RawMessage, params json.RawMessage) *rpcResponse {
	var get struct {
		Name      string            `json:"name"`
		Arguments map[string]string `json:"arguments"`
	}
	if err := json.Unmarshal(params, &get); err != nil || get.Name == "" {
		return errorResponse(id, codeInvalidParams, "invalid prompt")
	}
	for _, prompt := range s.provider.MCPPrompts() {
		if prompt.Name != get.Name {
			continue
		}
		text := prompt.Template
		for key, value := range get.Arguments {
			text = strings.ReplaceAll(text, "{{"+key+"}}", value)
		}
		return resultResponse(id, map[string]any{"messages": []any{map[string]any{
			"role": "user", "content": map[string]any{"type": "text", "text": text},
		}}})
	}
	return errorResponse(id, codeInvalidParams, "prompt not found")
}

func (s *Server) validate(tool coremcp.Tool, args map[string]any) error {
	if len(tool.InputSchema) == 0 {
		return nil
	}
	s.mu.Lock()
	schema, ok := s.schemas[tool.Name]
	if !ok {
		compiler := jsonschema.NewCompiler()
		resource := "tool://" + tool.Name
		document, err := jsonschema.UnmarshalJSON(bytes.NewReader(tool.InputSchema))
		if err != nil {
			s.mu.Unlock()
			return fmt.Errorf("invalid schema: %w", err)
		}
		if err := compiler.AddResource(resource, document); err != nil {
			s.mu.Unlock()
			return fmt.Errorf("invalid schema: %w", err)
		}
		compiled, err := compiler.Compile(resource)
		if err != nil {
			s.mu.Unlock()
			return fmt.Errorf("invalid schema: %w", err)
		}
		schema = compiled
		s.schemas[tool.Name] = schema
	}
	s.mu.Unlock()
	if err := schema.Validate(args); err != nil {
		return errors.New("arguments do not match inputSchema: " + err.Error())
	}
	return nil
}

const listPageSize = 50

func pageItems[T any](items []T, params json.RawMessage) ([]T, string, error) {
	var input struct {
		Cursor string `json:"cursor"`
	}
	if len(params) > 0 {
		if err := json.Unmarshal(params, &input); err != nil {
			return nil, "", errors.New("invalid pagination params")
		}
	}
	start := 0
	if input.Cursor != "" {
		parsed, err := strconv.Atoi(input.Cursor)
		if err != nil || parsed < 0 {
			return nil, "", errors.New("invalid cursor")
		}
		start = parsed
	}
	if start >= len(items) {
		return []T{}, "", nil
	}
	end := start + listPageSize
	if end > len(items) {
		end = len(items)
	}
	next := ""
	if end < len(items) {
		next = strconv.Itoa(end)
	}
	return items[start:end], next, nil
}

// Subscribe returns a channel for server-initiated notifications.
func (s *Server) Subscribe() (<-chan []byte, func()) {
	ch := make(chan []byte, 8)
	s.subMu.Lock()
	s.subscribers[ch] = struct{}{}
	s.subMu.Unlock()
	return ch, func() {
		s.subMu.Lock()
		if _, ok := s.subscribers[ch]; ok {
			delete(s.subscribers, ch)
			close(ch)
		}
		s.subMu.Unlock()
	}
}

// Publish sends a JSON-RPC notification to connected SSE clients.
func (s *Server) Publish(method string, params any) {
	message := map[string]any{"jsonrpc": "2.0", "method": method}
	if params != nil {
		message["params"] = params
	}
	raw, err := json.Marshal(message)
	if err != nil {
		return
	}
	s.subMu.Lock()
	defer s.subMu.Unlock()
	for ch := range s.subscribers {
		select {
		case ch <- raw:
		default:
		}
	}
}
