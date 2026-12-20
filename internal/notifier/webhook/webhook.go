// +----------------------------------------------------------------------
// | darkerjoe [ TheNightGaveMeBlackEyes,ButIUseThemToSearchForLight ]
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Author: darkerjoe <xujoehall@gmail.com> | <gzxuchao@163.com>
// +----------------------------------------------------------------------
// | Description: Webhook 通知渠道(企业微信/钉钉/飞书/通用)
// +----------------------------------------------------------------------
package webhook

import (
	"bytes"
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/darkerjoe/liongo/v8/core"
	"github.com/darkerjoe/liongo/v8/internal/x/maps"
)

type opts struct {
	URL      string            `json:"url"`
	Method   string            `json:"method"`
	Headers  map[string]string `json:"headers"`
	Platform string            `json:"platform"` // wecom | dingtalk | feishu | raw
	Template string            `json:"template"`
	Secret   string            `json:"secret"` // 钉钉加签密钥
	Timeout  int               `json:"timeout"`
}

// Webhook Webhook 通知
type Webhook struct {
	opts opts
}

// New 架构函数
func New(config map[string]any) (core.Notifier, error) {
	ins := &Webhook{opts: opts{Method: http.MethodPost, Timeout: 5}}
	if config != nil {
		if err := maps.Map2Struct(config, &ins.opts); err != nil {
			return nil, fmt.Errorf("notifier.webhook: convert configuration: %w", err)
		}
	}
	if ins.opts.URL == "" {
		return nil, errors.New("notifier.webhook: url is required")
	}
	if ins.opts.Method == "" {
		ins.opts.Method = http.MethodPost
	}
	if ins.opts.Timeout <= 0 {
		ins.opts.Timeout = 5
	}
	return ins, nil
}

// Channel 返回渠道名
func (w *Webhook) Channel() string { return "webhook" }

// Send 发送 webhook
func (w *Webhook) Send(ctx context.Context, msg core.Message) error {
	content := msg.Body
	if msg.Subject != "" {
		content = msg.Subject + "\n" + msg.Body
	}

	var payload []byte
	switch strings.ToLower(w.opts.Platform) {
	case "wecom", "dingtalk":
		payload, _ = json.Marshal(map[string]any{
			"msgtype": "text",
			"text":    map[string]string{"content": content},
		})
	case "feishu":
		payload, _ = json.Marshal(map[string]any{
			"msg_type": "text",
			"content":  map[string]string{"text": content},
		})
	default:
		if w.opts.Template != "" {
			filled := strings.ReplaceAll(w.opts.Template, "{{subject}}", msg.Subject)
			filled = strings.ReplaceAll(filled, "{{body}}", msg.Body)
			payload = []byte(filled)
		} else {
			payload, _ = json.Marshal(map[string]any{
				"subject": msg.Subject,
				"body":    msg.Body,
				"level":   msg.Level,
			})
		}
	}

	target := w.opts.URL
	if strings.EqualFold(w.opts.Platform, "dingtalk") && w.opts.Secret != "" {
		target = signDingTalk(w.opts.URL, w.opts.Secret)
	}

	timeout := time.Duration(w.opts.Timeout) * time.Second
	reqCtx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()

	req, err := http.NewRequestWithContext(reqCtx, w.opts.Method, target, bytes.NewReader(payload))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json; charset=utf-8")
	for key, val := range w.opts.Headers {
		req.Header.Set(key, val)
	}

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		body, _ := io.ReadAll(io.LimitReader(resp.Body, 512))
		return fmt.Errorf("notifier.webhook: status %d: %s", resp.StatusCode, string(body))
	}
	return nil
}

// signDingTalk 生成钉钉加签 URL
func signDingTalk(rawURL, secret string) string {
	timestamp := strconv.FormatInt(time.Now().UnixMilli(), 10)
	stringToSign := timestamp + "\n" + secret
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write([]byte(stringToSign))
	sign := url.QueryEscape(base64.StdEncoding.EncodeToString(mac.Sum(nil)))

	sep := "?"
	if strings.Contains(rawURL, "?") {
		sep = "&"
	}
	return rawURL + sep + "timestamp=" + timestamp + "&sign=" + sign
}

func init() {
	core.RegisterNotifier("webhook", New)
}
