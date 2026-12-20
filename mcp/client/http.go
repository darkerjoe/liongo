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
package client

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"sync"
	"time"
)

type HTTPTransport struct {
	Endpoint     string
	Client       *http.Client
	Timeout      time.Duration
	MaxRetries   int
	RetryBackoff time.Duration
	mu           sync.Mutex
	sessionID    string
	handlerMu    sync.RWMutex
	handler      NotificationHandler
	sseMu        sync.Mutex
	sseStarted   bool
	sseCancel    context.CancelFunc
}

func NewHTTP(endpoint string) *HTTPTransport {
	return &HTTPTransport{
		Endpoint:     endpoint,
		Client:       &http.Client{Timeout: 30 * time.Second},
		Timeout:      30 * time.Second,
		MaxRetries:   2,
		RetryBackoff: 50 * time.Millisecond,
	}
}

func (t *HTTPTransport) RoundTrip(ctx context.Context, payload []byte) ([]byte, error) {
	if t.Timeout > 0 {
		var cancel context.CancelFunc
		ctx, cancel = context.WithTimeout(ctx, t.Timeout)
		defer cancel()
	}
	method := requestMethod(payload)
	safe := isSafeMethod(method)
	attempts := 1
	if safe && t.MaxRetries > 0 {
		attempts += t.MaxRetries
	}
	var lastErr error
	for attempt := 0; attempt < attempts; attempt++ {
		if attempt > 0 && t.RetryBackoff > 0 {
			select {
			case <-ctx.Done():
				return nil, ctx.Err()
			case <-time.After(t.RetryBackoff * time.Duration(attempt)):
			}
		}
		body, retry, err := t.roundTripOnce(ctx, payload)
		if err == nil {
			return body, nil
		}
		lastErr = err
		if !retry || !safe {
			return nil, err
		}
	}
	return nil, lastErr
}

func (t *HTTPTransport) roundTripOnce(ctx context.Context, payload []byte) ([]byte, bool, error) {
	request, err := http.NewRequestWithContext(ctx, http.MethodPost, t.Endpoint, bytes.NewReader(payload))
	if err != nil {
		return nil, false, err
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
		return nil, true, err
	}
	defer response.Body.Close()
	if response.StatusCode >= 500 {
		body, _ := io.ReadAll(io.LimitReader(response.Body, 4096))
		return nil, true, fmt.Errorf("mcp client: http %d: %s", response.StatusCode, body)
	}
	if response.StatusCode < 200 || response.StatusCode >= 300 {
		body, _ := io.ReadAll(io.LimitReader(response.Body, 4096))
		return nil, false, fmt.Errorf("mcp client: http %d: %s", response.StatusCode, body)
	}
	if session := response.Header.Get("Mcp-Session-Id"); session != "" {
		t.mu.Lock()
		t.sessionID = session
		t.mu.Unlock()
		t.startSSE()
	}
	body, err := io.ReadAll(io.LimitReader(response.Body, 8<<20))
	return body, false, err
}

func (t *HTTPTransport) SetNotificationHandler(handler NotificationHandler) {
	t.handlerMu.Lock()
	t.handler = handler
	t.handlerMu.Unlock()
	t.startSSE()
}

func (t *HTTPTransport) startSSE() {
	t.handlerMu.RLock()
	handler := t.handler
	t.handlerMu.RUnlock()
	if handler == nil {
		return
	}
	t.mu.Lock()
	session := t.sessionID
	t.mu.Unlock()
	if session == "" {
		return
	}
	t.sseMu.Lock()
	if t.sseStarted {
		t.sseMu.Unlock()
		return
	}
	ctx, cancel := context.WithCancel(context.Background())
	t.sseStarted = true
	t.sseCancel = cancel
	t.sseMu.Unlock()
	go t.readSSE(ctx, session, handler)
}

func (t *HTTPTransport) readSSE(ctx context.Context, session string, handler NotificationHandler) {
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, t.Endpoint, nil)
	if err != nil {
		return
	}
	request.Header.Set("Accept", "text/event-stream")
	request.Header.Set("Mcp-Session-Id", session)
	client := &http.Client{Transport: t.Client.Transport}
	response, err := client.Do(request)
	if err != nil {
		return
	}
	defer response.Body.Close()
	scanner := bufio.NewScanner(response.Body)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if !strings.HasPrefix(line, "data:") {
			continue
		}
		raw := strings.TrimSpace(strings.TrimPrefix(line, "data:"))
		var message struct {
			Method string          `json:"method"`
			Params json.RawMessage `json:"params"`
		}
		if err := json.Unmarshal([]byte(raw), &message); err != nil || message.Method == "" {
			continue
		}
		handler(Notification{Method: message.Method, Params: message.Params})
	}
}

func (t *HTTPTransport) Close() error {
	t.sseMu.Lock()
	if t.sseCancel != nil {
		t.sseCancel()
		t.sseCancel = nil
	}
	t.sseStarted = false
	t.sseMu.Unlock()
	return nil
}

func requestMethod(payload []byte) string {
	var request struct {
		Method string `json:"method"`
	}
	_ = json.Unmarshal(payload, &request)
	return request.Method
}

func isSafeMethod(method string) bool {
	return method == "initialize" ||
		method == "ping" ||
		method == "tools/list" ||
		method == "resources/list" ||
		method == "resources/read" ||
		method == "prompts/list" ||
		method == "prompts/get" ||
		strings.HasSuffix(method, "/list")
}
