// +----------------------------------------------------------------------
// | darkerjoe [ TheNightGaveMeBlackEyes,ButIUseThemToSearchForLight ]
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Author: darkerjoe <xujoehall@gmail.com> | <gzxuchao@163.com>
// +----------------------------------------------------------------------
// | Description: MCP Client：initialize / tools/list / tools/call
// +----------------------------------------------------------------------
package client

import (
	"context"
	"encoding/json"
	"fmt"
	"sync/atomic"
)

// Transport sends one JSON-RPC request and returns one response.
type Transport interface {
	RoundTrip(ctx context.Context, payload []byte) ([]byte, error)
	Close() error
}

// Notification is a server-initiated JSON-RPC notification.
type Notification struct {
	Method string
	Params json.RawMessage
}

// NotificationHandler receives server-initiated notifications.
type NotificationHandler func(Notification)

// NotificationTransport is implemented by transports that can receive notifications.
type NotificationTransport interface {
	SetNotificationHandler(handler NotificationHandler)
}

// OnNotification registers a callback for server notifications.
func (c *Client) OnNotification(handler NotificationHandler) {
	if transport, ok := c.transport.(NotificationTransport); ok {
		transport.SetNotificationHandler(handler)
	}
}

// Tool is an MCP tool description.
type Tool struct {
	Name        string          `json:"name"`
	Description string          `json:"description"`
	InputSchema json.RawMessage `json:"inputSchema"`
}

// Content is one MCP content block.
type Content struct {
	Type string `json:"type"`
	Text string `json:"text,omitempty"`
}

// CallResult is the result of tools/call.
type CallResult struct {
	Content           []Content `json:"content"`
	StructuredContent any       `json:"structuredContent,omitempty"`
	IsError           bool      `json:"isError"`
}

// ServerInfo is returned by initialize.
type ServerInfo struct {
	ProtocolVersion string         `json:"protocolVersion"`
	Capabilities    map[string]any `json:"capabilities"`
	ServerInfo      map[string]any `json:"serverInfo"`
}

// RPCError is a JSON-RPC error response.
type RPCError struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
	Data    any    `json:"data,omitempty"`
}

func (e *RPCError) Error() string {
	return fmt.Sprintf("mcp rpc error %d: %s", e.Code, e.Message)
}

type Client struct {
	transport Transport
	nextID    atomic.Int64
}

func New(transport Transport) *Client {
	return &Client{transport: transport}
}

func (c *Client) Close() error {
	if c.transport == nil {
		return nil
	}
	return c.transport.Close()
}

func (c *Client) Initialize(ctx context.Context) (ServerInfo, error) {
	var result ServerInfo
	err := c.call(ctx, "initialize", map[string]any{
		"protocolVersion": "2025-06-18",
		"capabilities":    map[string]any{},
		"clientInfo":      map[string]any{"name": "liongo-mcp-client", "version": "1.0.0"},
	}, &result)
	return result, err
}

func (c *Client) ListTools(ctx context.Context) ([]Tool, error) {
	var tools []Tool
	cursor := ""
	for {
		params := map[string]any{}
		if cursor != "" {
			params["cursor"] = cursor
		}
		var result struct {
			Tools      []Tool `json:"tools"`
			NextCursor string `json:"nextCursor"`
		}
		if err := c.call(ctx, "tools/list", params, &result); err != nil {
			return nil, err
		}
		tools = append(tools, result.Tools...)
		if result.NextCursor == "" {
			return tools, nil
		}
		cursor = result.NextCursor
	}
}

func (c *Client) CallTool(ctx context.Context, name string, arguments map[string]any) (CallResult, error) {
	var result CallResult
	err := c.call(ctx, "tools/call", map[string]any{"name": name, "arguments": arguments}, &result)
	return result, err
}

func (c *Client) call(ctx context.Context, method string, params any, result any) error {
	if c.transport == nil {
		return fmt.Errorf("mcp client: nil transport")
	}
	id := c.nextID.Add(1)
	request := map[string]any{"jsonrpc": "2.0", "id": id, "method": method, "params": params}
	payload, err := json.Marshal(request)
	if err != nil {
		return err
	}
	raw, err := c.transport.RoundTrip(ctx, payload)
	if err != nil {
		return err
	}
	var response struct {
		JSONRPC string          `json:"jsonrpc"`
		ID      json.RawMessage `json:"id"`
		Result  json.RawMessage `json:"result"`
		Error   *RPCError       `json:"error"`
	}
	if err := json.Unmarshal(raw, &response); err != nil {
		return fmt.Errorf("mcp client: decode response: %w", err)
	}
	if response.Error != nil {
		return response.Error
	}
	if len(response.Result) == 0 {
		return fmt.Errorf("mcp client: empty result")
	}
	if err := json.Unmarshal(response.Result, result); err != nil {
		return fmt.Errorf("mcp client: decode result: %w", err)
	}
	return nil
}
