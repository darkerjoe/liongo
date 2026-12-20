// +----------------------------------------------------------------------
// | darkerjoe [ TheNightGaveMeBlackEyes,ButIUseThemToSearchForLight ]
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Author: darkerjoe <xujoehall@gmail.com> | <gzxuchao@163.com>
// +----------------------------------------------------------------------
// | Description: 日志告警适配器: 把满足级别的日志转成通知
// +----------------------------------------------------------------------
package alert

import (
	"context"
	"encoding/json"
	"strings"
	"time"

	"github.com/darkerjoe/liongo/v8/core"
)

// Options 告警钩子配置
type Options struct {
	Name     string   // 钩子名, 默认 "alert"
	MinLevel string   // 最低触发级别, 默认 "ERROR"
	To       []string // 收件人/群地址
	Subject  string   // 固定主题(为空时自动生成)
	Format   string   // 正文格式 text|html
	Timeout  int      // 发送超时(秒), 默认 5
}

// levelOrder 等级权重
var levelOrder = map[string]int{
	"TRACE":     -8,
	"DEBUG":     -4,
	"INFO":      0,
	"NOTICE":    1,
	"WARN":      4,
	"ERROR":     8,
	"FATAL":     12,
	"EMERGENCY": 16,
}

// Hook 日志告警钩子
type Hook struct {
	name     string
	minLevel int
	notifier core.Notifier
	to       []string
	subject  string
	format   string
	timeout  time.Duration
}

// New 架构函数
func New(notifier core.Notifier, opts Options) *Hook {
	hook := &Hook{
		name:     opts.Name,
		notifier: notifier,
		to:       opts.To,
		subject:  opts.Subject,
		format:   opts.Format,
		timeout:  5 * time.Second,
	}
	if hook.name == "" {
		hook.name = "alert"
	}
	hook.minLevel = levelOrder["ERROR"]
	if opts.MinLevel != "" {
		if level, ok := levelOrder[strings.ToUpper(opts.MinLevel)]; ok {
			hook.minLevel = level
		}
	}
	if opts.Timeout > 0 {
		hook.timeout = time.Duration(opts.Timeout) * time.Second
	}
	return hook
}

// Name 返回钩子名称
func (h *Hook) Name() string { return h.name }

// OnRecord 达到级别时发送通知
func (h *Hook) OnRecord(level string, msg string, attrs map[string]any) {
	level = strings.ToUpper(level)
	current, ok := levelOrder[level]
	if !ok || current < h.minLevel {
		return
	}
	if h.notifier == nil {
		return
	}

	body := msg
	if len(attrs) > 0 {
		if data, err := json.Marshal(attrs); err == nil {
			body = body + "\n" + string(data)
		}
	}
	subject := h.subject
	if subject == "" {
		subject = "[Liongo] " + level + ": " + truncate(msg, 80)
	}

	ctx, cancel := context.WithTimeout(context.Background(), h.timeout)
	defer cancel()
	_ = h.notifier.Send(ctx, core.Message{
		Channel: h.notifier.Channel(),
		To:      h.to,
		Subject: subject,
		Body:    body,
		Format:  h.format,
		Level:   level,
		Meta:    attrs,
	})
}

// truncate 截断字符串
func truncate(s string, size int) string {
	if len(s) <= size {
		return s
	}
	return s[:size] + "..."
}
