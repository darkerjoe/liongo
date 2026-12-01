// +----------------------------------------------------------------------
// | darkerjoe [ TheNightGaveMeBlackEyes,ButIUseThemToSearchForLight ]
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Author: darkerjoe <xujoehall@gmail.com> | <gzxuchao@163.com>
// +----------------------------------------------------------------------
// | Description: Notifier 通知组件契约
// +----------------------------------------------------------------------
package core

import (
	"context"
	"fmt"
)

// Message 通知消息
type Message struct {
	Channel string         // 渠道: email | sms | wechat | webhook
	To      []string       // 收件人/手机号/用户ID/群机器人地址
	Subject string         // 主题
	Body    string         // 正文
	Format  string         // text | html | json
	Level   string         // 关联的日志等级(可选)
	Meta    map[string]any // 业务透传(可用 idempotency_key)
}

// Notifier 通知渠道
type Notifier interface {
	// Channel 返回渠道名
	Channel() string
	// Send 发送通知
	Send(ctx context.Context, msg Message) error
}

// NotifierFactory 工厂函数类型
type NotifierFactory func(config map[string]any) (Notifier, error)

// notifierStore 组件注册存储
var notifierStore = make(map[string]NotifierFactory)

// RegisterNotifier 注册通知渠道
func RegisterNotifier(name string, factory NotifierFactory) {
	if _, exists := notifierStore[name]; exists {
		panic(fmt.Sprintf("the Notifier component %s already registered", name))
	}
	notifierStore[name] = factory
}

// NewNotifier 选择通知渠道并实例化
func NewNotifier(name string, config map[string]any) (Notifier, error) {
	if fn, ok := notifierStore[name]; ok {
		return fn(config)
	}
	return nil, fmt.Errorf("the Notifier component %s not found", name)
}
