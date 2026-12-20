// +----------------------------------------------------------------------
// | darkerjoe [ TheNightGaveMeBlackEyes,ButIUseThemToSearchForLight ]
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Author: darkerjoe <xujoehall@gmail.com> | <gzxuchao@163.com>
// +----------------------------------------------------------------------
// | Description: Email 通知渠道(465 隐式 TLS / 587 STARTTLS)
// +----------------------------------------------------------------------
package email

import (
	"context"
	"crypto/tls"
	"errors"
	"fmt"
	"net"
	"net/smtp"
	"strings"
	"sync"
	"time"

	"github.com/darkerjoe/liongo/v8/core"
	"github.com/darkerjoe/liongo/v8/internal/x/maps"
)

type opts struct {
	Host     string   `json:"host"`
	Port     string   `json:"port"`
	Username string   `json:"username"`
	Password string   `json:"password"`
	Passwd   string   `json:"passwd"`
	From     string   `json:"from"`
	To       []string `json:"to"`
	Timeout  int      `json:"timeout"`
}

// Email 邮件通知
type Email struct {
	opts opts
	mu   sync.Mutex
}

// New 架构函数
func New(config map[string]any) (core.Notifier, error) {
	ins := &Email{opts: opts{Timeout: 5}}
	if config != nil {
		if err := maps.Map2Struct(config, &ins.opts); err != nil {
			return nil, fmt.Errorf("notifier.email: convert configuration: %w", err)
		}
	}
	if ins.opts.Password == "" {
		ins.opts.Password = ins.opts.Passwd
	}
	if ins.opts.Host == "" || ins.opts.Port == "" {
		return nil, errors.New("notifier.email: host and port are required")
	}
	if ins.opts.From == "" {
		return nil, errors.New("notifier.email: from is required")
	}
	if ins.opts.Timeout <= 0 {
		ins.opts.Timeout = 5
	}
	return ins, nil
}

// Channel 返回渠道名
func (e *Email) Channel() string { return "email" }

// Send 发送邮件, 失败时重试一次
func (e *Email) Send(ctx context.Context, msg core.Message) error {
	e.mu.Lock()
	defer e.mu.Unlock()

	to := msg.To
	if len(to) == 0 {
		to = e.opts.To
	}
	if len(to) == 0 {
		return errors.New("notifier.email: recipient is empty")
	}

	var lastErr error
	for attempt := 0; attempt < 2; attempt++ {
		if err := e.sendOnce(ctx, to, msg); err != nil {
			lastErr = err
			if ctx.Err() != nil {
				break
			}
			continue
		}
		return nil
	}
	return lastErr
}

// sendOnce 单次发送
func (e *Email) sendOnce(ctx context.Context, to []string, msg core.Message) error {
	subject := msg.Subject
	if subject == "" {
		subject = "Liongo Notification"
	}
	contentType := "text/plain; charset=UTF-8"
	if strings.EqualFold(msg.Format, "html") {
		contentType = "text/html; charset=UTF-8"
	}
	raw := fmt.Sprintf(
		"To: %s\r\nSubject: %s\r\nContent-Type: %s\r\nMIME-Version: 1.0\r\n\r\n%s\r\n",
		strings.Join(to, ","), subject, contentType, msg.Body,
	)
	timeout := time.Duration(e.opts.Timeout) * time.Second
	addr := net.JoinHostPort(e.opts.Host, e.opts.Port)

	var conn net.Conn
	var err error
	if e.opts.Port == "465" {
		dialer := &net.Dialer{Timeout: timeout}
		conn, err = tls.DialWithDialer(dialer, "tcp", addr, &tls.Config{ServerName: e.opts.Host})
	} else {
		dialer := &net.Dialer{Timeout: timeout}
		conn, err = dialer.DialContext(ctx, "tcp", addr)
	}
	if err != nil {
		return err
	}
	defer conn.Close()
	_ = conn.SetDeadline(time.Now().Add(timeout))

	client, err := smtp.NewClient(conn, e.opts.Host)
	if err != nil {
		return err
	}
	defer client.Quit()

	if e.opts.Port != "465" {
		if ok, _ := client.Extension("STARTTLS"); ok {
			if err := client.StartTLS(&tls.Config{ServerName: e.opts.Host}); err != nil {
				return err
			}
		}
	}
	auth := smtp.PlainAuth("", e.opts.From, e.opts.Password, e.opts.Host)
	if err := client.Auth(auth); err != nil {
		return err
	}
	if err := client.Mail(e.opts.From); err != nil {
		return err
	}
	for _, rcpt := range to {
		if err := client.Rcpt(rcpt); err != nil {
			return err
		}
	}
	writer, err := client.Data()
	if err != nil {
		return err
	}
	if _, err := writer.Write([]byte(raw)); err != nil {
		return err
	}
	return writer.Close()
}

func init() {
	core.RegisterNotifier("email", New)
}
