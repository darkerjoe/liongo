// +----------------------------------------------------------------------
// | darkerjoe [ TheNightGaveMeBlackEyes,ButIUseThemToSearchForLight ]
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Author: darkerjoe <xujoehall@gmail.com> | <gzxuchao@163.com>
// +----------------------------------------------------------------------
// | Description: Email 邮件日志驱动实现类
// +----------------------------------------------------------------------
package logger

import (
	"bytes"
	"context"
	"crypto/tls"
	"fmt"
	"net"
	"net/smtp"
	"strings"
	"sync"
	"time"

	"github.com/darkerjoe/liongo/v8/internal/x/maps"
)

type Email struct {
	base
	opts *emailOpts

	mu   sync.Mutex
	host string   // smtp host
	port string   // smtp 端口
	from string   // 发件人
	pass string   // smtp 密码
	to   []string // 收件人列表
}

// 架构函数
func NewEmail(ctx context.Context, config map[string]any) *Email {
	// 先分配配置对象, 避免把 nil 指针传给 Map2Struct
	ins := &Email{opts: &emailOpts{}}
	// 默认配置
	var err error
	rawOpts := defaultEmailOpts
	if config != nil && len(config) != 0 {
		rawOpts, err = maps.DeepMerge(rawOpts, config)
		if err != nil {
			panic(fmt.Errorf("Logger.Email error, merge configuration failed: %w", err))
		}
	}
	// 配置项转配置结构体
	if err := maps.Map2Struct(rawOpts, ins.opts); err != nil {
		panic(fmt.Errorf("Logger.Email error, configuration conversion failed: %w", err))
	}
	ins.opts.Ctx = ctx

	// 注册子类
	ins.subclass = subclass{
		abWrite: ins.abWrite,
		flush:   ins.Flush,
	}
	// 初始化 logger
	ins.Initialize(ins.opts)
	// 启动定时刷新
	ins.startTicker()

	return ins
}

// 实现子类 abstract 方法
func (e *Email) abWrite(rb bytes.Buffer) error {
	// 邮件主题
	subject := fmt.Sprintf("日志批量报告 %d 条", e.countLine(rb))
	// 邮件发送
	return e.send(e.opts.Host, e.opts.Port, e.opts.From, e.opts.Pass, e.opts.To, subject, rb)
}

// 实现接口方法: 日志内容发送邮件, 一封邮件包含所有日志
// 缓冲区刷新由父类 Flush 完成, 这里只做发送
func (e *Email) Write() error {
	return e.Flush()
}

// 实现接口方法: 关闭句柄: 停止定时器并发送剩余日志
func (e *Email) Close() error {
	e.stopTicker()
	return e.Flush()
}

// ---------- helper method: private
// 邮件处理发送
// 内部加锁一次即可, 调用方不得已持有 e.mu (否则死锁)
func (e *Email) send(host, port, from, passwd string, to []string, subject string, data bytes.Buffer) error {
	e.mu.Lock()
	defer e.mu.Unlock()
	if host == "" || port == "" {
		return fmt.Errorf("logger.email: host/port cannot be empty")
	}
	smtpAuth := smtp.PlainAuth("", from, passwd, host)
	// 邮件主体
	body := data.String()
	msg := []byte{}
	msg = fmt.Appendf(msg, "To: %s\r\n"+
		"Subject: %s\r\n"+
		"Content-Type: text/plain; charset=UTF-8\r\n"+
		"\r\n%s\r\n",
		strings.Join(to, ","),
		subject,
		body,
	)
	address := host + ":" + port
	// 连接与读写都要有超时, 避免 SMTP 卡住时占满 Flush 调用
	dialer := &net.Dialer{Timeout: 10 * time.Second}
	conn, err := tls.DialWithDialer(dialer, "tcp", address, &tls.Config{ServerName: host})
	if err != nil {
		return err
	}
	defer conn.Close()
	_ = conn.SetDeadline(time.Now().Add(15 * time.Second))
	// 创建 smtp 客户端
	client, err := smtp.NewClient(conn, host)
	if err != nil {
		return err
	}
	defer client.Quit()
	if err = client.Auth(smtpAuth); err != nil {
		return err
	}
	if err = client.Mail(from); err != nil {
		return err
	}
	for _, addr := range to {
		if err = client.Rcpt(addr); err != nil {
			return err
		}
	}
	w, err := client.Data()
	if err != nil {
		return err
	}
	_, err = w.Write(msg)
	if err != nil {
		return err
	}
	err = w.Close()
	return err
}
