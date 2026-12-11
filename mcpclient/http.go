// +----------------------------------------------------------------------
// | darkerjoe [ TheNightGaveMeBlackEyes,ButIUseThemToSearchForLight ]
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Author: darkerjoe <xujoehall@gmail.com> | <gzxuchao@163.com>
// +----------------------------------------------------------------------
// | Description: MCP Client HTTP transport
// +----------------------------------------------------------------------
package mcpclient

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"net/http"
	"sync"
)

type HTTPTransport struct {
	Endpoint  string
	Client    *http.Client
	mu        sync.Mutex
	sessionID string
}

func NewHTTP(endpoint string) *HTTPTransport {
	return &HTTPTransport{Endpoint: endpoint, Client: http.DefaultClient}
}

func (t *HTTPTransport) RoundTrip(ctx context.Context, payload []byte) ([]byte, error) {
	request, err := http.NewRequestWithContext(ctx, http.MethodPost, t.Endpoint, bytes.NewReader(payload))
	if err != nil {
		return nil, err
	}
	request.Header.Set("Content-Type", "application/json")
	request.Header.Set("Accept", "application/json, text/event-stream")
	t.mu.Lock()
	if t.sessionID != "" {
		request.Header.Set("Mcp-Session-Id", t.sessionID)
	}
	t.mu.Unlock()
	response, err := t.Client.Do(request)
	if err != nil {
		return nil, err
	}
	defer response.Body.Close()
	if response.StatusCode < 200 || response.StatusCode >= 300 {
		body, _ := io.ReadAll(io.LimitReader(response.Body, 4096))
		return nil, fmt.Errorf("mcpclient: http %d: %s", response.StatusCode, body)
	}
	if session := response.Header.Get("Mcp-Session-Id"); session != "" {
		t.mu.Lock()
		t.sessionID = session
		t.mu.Unlock()
	}
	return io.ReadAll(io.LimitReader(response.Body, 8<<20))
}

func (t *HTTPTransport) Close() error { return nil }
