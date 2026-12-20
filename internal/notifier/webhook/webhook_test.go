// +----------------------------------------------------------------------
// | darkerjoe [ TheNightGaveMeBlackEyes,ButIUseThemToSearchForLight ]
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Author: darkerjoe <xujoehall@gmail.com> | <gzxuchao@163.com>
// +----------------------------------------------------------------------
// | Description: Webhook 通知渠道测试
// +----------------------------------------------------------------------

package webhook

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/darkerjoe/liongo/v8/core"
)

func TestWebhookWecomPayload(t *testing.T) {
	var got []byte
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		got, _ = io.ReadAll(r.Body)
		w.WriteHeader(http.StatusOK)
	}))
	defer srv.Close()

	notifier, err := New(map[string]any{"url": srv.URL, "platform": "wecom"})
	if err != nil {
		t.Fatal(err)
	}
	if err := notifier.Send(context.Background(), core.Message{Subject: "s", Body: "b"}); err != nil {
		t.Fatal(err)
	}

	var payload struct {
		MsgType string `json:"msgtype"`
		Text    struct {
			Content string `json:"content"`
		} `json:"text"`
	}
	if err := json.Unmarshal(got, &payload); err != nil {
		t.Fatalf("payload = %s", got)
	}
	if payload.MsgType != "text" || !strings.Contains(payload.Text.Content, "s") {
		t.Errorf("payload = %s", got)
	}
}

func TestWebhookTemplate(t *testing.T) {
	var got string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		data, _ := io.ReadAll(r.Body)
		got = string(data)
		w.WriteHeader(http.StatusOK)
	}))
	defer srv.Close()

	notifier, err := New(map[string]any{
		"url":      srv.URL,
		"platform": "raw",
		"template": `{"text":"{{subject}}|{{body}}"}`,
	})
	if err != nil {
		t.Fatal(err)
	}
	if err := notifier.Send(context.Background(), core.Message{Subject: "S", Body: "B"}); err != nil {
		t.Fatal(err)
	}
	if got != `{"text":"S|B"}` {
		t.Errorf("body = %q", got)
	}
}

func TestWebhookNon2xx(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
		_, _ = w.Write([]byte("boom"))
	}))
	defer srv.Close()

	notifier, _ := New(map[string]any{"url": srv.URL})
	if err := notifier.Send(context.Background(), core.Message{Body: "x"}); err == nil {
		t.Fatal("非 2xx 应返回错误")
	}
}

func TestWebhookDingTalkSign(t *testing.T) {
	var query string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		query = r.URL.RawQuery
		w.WriteHeader(http.StatusOK)
	}))
	defer srv.Close()

	notifier, err := New(map[string]any{
		"url":      srv.URL,
		"platform": "dingtalk",
		"secret":   "SECRET",
	})
	if err != nil {
		t.Fatal(err)
	}
	if err := notifier.Send(context.Background(), core.Message{Body: "x"}); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(query, "timestamp=") || !strings.Contains(query, "sign=") {
		t.Errorf("query = %q", query)
	}
}
