// +----------------------------------------------------------------------
// | darkerjoe [ TheNightGaveMeBlackEyes,ButIUseThemToSearchForLight ]
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Author: darkerjoe <xujoehall@gmail.com> | <gzxuchao@163.com>
// +----------------------------------------------------------------------
// | Description: 极简 RESP2 客户端(零第三方依赖), 仅覆盖框架需要的基础命令
// +----------------------------------------------------------------------
package redisx

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"io"
	"net"
	"strconv"
	"strings"
	"sync"
	"time"
)

// Config 连接配置
type Config struct {
	Addr     string        // host:port
	Password string        // AUTH 密码, 为空则不认证
	DB       int           // SELECT 库号
	Timeout  time.Duration // 单次命令超时
	MaxIdle  int           // 空闲连接上限
}

// RedisError 服务端返回的错误
type RedisError string

func (e RedisError) Error() string { return string(e) }

// ErrNil key 不存在
var ErrNil = errors.New("redis: nil")

// Client 极简 Redis 客户端
type Client struct {
	cfg  Config
	mu   sync.Mutex
	idle []*conn
}

type conn struct {
	nc net.Conn
	br *bufio.Reader
	bw *bufio.Writer
}

// New 创建客户端
func New(cfg Config) *Client {
	if cfg.Timeout <= 0 {
		cfg.Timeout = 3 * time.Second
	}
	if cfg.MaxIdle <= 0 {
		cfg.MaxIdle = 8
	}
	return &Client{cfg: cfg}
}

// Close 关闭所有空闲连接
func (c *Client) Close() error {
	c.mu.Lock()
	idle := c.idle
	c.idle = nil
	c.mu.Unlock()
	for _, item := range idle {
		_ = item.nc.Close()
	}
	return nil
}

// Ping 探活
func (c *Client) Ping(ctx context.Context) error {
	reply, err := c.Do(ctx, "PING")
	if err != nil {
		return err
	}
	if str, ok := reply.(string); !ok || strings.ToUpper(str) != "PONG" {
		return fmt.Errorf("redis: unexpected ping reply %v", reply)
	}
	return nil
}

// Do 执行命令
func (c *Client) Do(ctx context.Context, args ...any) (any, error) {
	if len(args) == 0 {
		return nil, errors.New("redis: empty command")
	}
	item, err := c.getConn(ctx)
	if err != nil {
		return nil, err
	}
	reusable := true
	defer func() { c.putConn(item, reusable) }()

	deadline := time.Now().Add(c.cfg.Timeout)
	if ctxDeadline, ok := ctx.Deadline(); ok && ctxDeadline.Before(deadline) {
		deadline = ctxDeadline
	}
	_ = item.nc.SetDeadline(deadline)

	if err := writeCommand(item.bw, args); err != nil {
		reusable = false
		return nil, err
	}
	if err := item.bw.Flush(); err != nil {
		reusable = false
		return nil, err
	}
	reply, err := readReply(item.br)
	if err != nil {
		if !errors.Is(err, ErrNil) {
			if _, ok := err.(RedisError); !ok {
				reusable = false
			}
		}
		return nil, err
	}
	return reply, nil
}

// getConn 从池中取连接, 没有则新建
func (c *Client) getConn(ctx context.Context) (*conn, error) {
	c.mu.Lock()
	if n := len(c.idle); n > 0 {
		item := c.idle[n-1]
		c.idle = c.idle[:n-1]
		c.mu.Unlock()
		return item, nil
	}
	c.mu.Unlock()

	dialer := &net.Dialer{Timeout: c.cfg.Timeout}
	nc, err := dialer.DialContext(ctx, "tcp", c.cfg.Addr)
	if err != nil {
		return nil, err
	}
	item := &conn{
		nc: nc,
		br: bufio.NewReader(nc),
		bw: bufio.NewWriter(nc),
	}
	_ = nc.SetDeadline(time.Now().Add(c.cfg.Timeout))

	if c.cfg.Password != "" {
		if err := writeCommand(item.bw, []any{"AUTH", c.cfg.Password}); err != nil {
			_ = nc.Close()
			return nil, err
		}
		if err := item.bw.Flush(); err != nil {
			_ = nc.Close()
			return nil, err
		}
		if _, err := readReply(item.br); err != nil {
			_ = nc.Close()
			return nil, err
		}
	}
	if c.cfg.DB != 0 {
		if err := writeCommand(item.bw, []any{"SELECT", c.cfg.DB}); err != nil {
			_ = nc.Close()
			return nil, err
		}
		if err := item.bw.Flush(); err != nil {
			_ = nc.Close()
			return nil, err
		}
		if _, err := readReply(item.br); err != nil {
			_ = nc.Close()
			return nil, err
		}
	}
	return item, nil
}

// putConn 归还连接
func (c *Client) putConn(item *conn, reusable bool) {
	if !reusable {
		_ = item.nc.Close()
		return
	}
	_ = item.nc.SetDeadline(time.Time{})
	c.mu.Lock()
	if len(c.idle) >= c.cfg.MaxIdle {
		c.mu.Unlock()
		_ = item.nc.Close()
		return
	}
	c.idle = append(c.idle, item)
	c.mu.Unlock()
}

// writeCommand 写 RESP 数组
func writeCommand(bw *bufio.Writer, args []any) error {
	if _, err := fmt.Fprintf(bw, "*%d\r\n", len(args)); err != nil {
		return err
	}
	for _, arg := range args {
		var data []byte
		switch value := arg.(type) {
		case string:
			data = []byte(value)
		case []byte:
			data = value
		case int:
			data = []byte(strconv.Itoa(value))
		case int64:
			data = []byte(strconv.FormatInt(value, 10))
		default:
			data = []byte(fmt.Sprint(value))
		}
		if _, err := fmt.Fprintf(bw, "$%d\r\n", len(data)); err != nil {
			return err
		}
		if _, err := bw.Write(data); err != nil {
			return err
		}
		if _, err := bw.WriteString("\r\n"); err != nil {
			return err
		}
	}
	return nil
}

// readReply 读 RESP 回复
func readReply(br *bufio.Reader) (any, error) {
	prefix, err := br.ReadByte()
	if err != nil {
		return nil, err
	}
	switch prefix {
	case '+':
		line, err := readLine(br)
		return line, err
	case '-':
		line, err := readLine(br)
		if err != nil {
			return nil, err
		}
		return nil, RedisError(line)
	case ':':
		line, err := readLine(br)
		if err != nil {
			return nil, err
		}
		return strconv.ParseInt(line, 10, 64)
	case '$':
		line, err := readLine(br)
		if err != nil {
			return nil, err
		}
		size, err := strconv.Atoi(line)
		if err != nil {
			return nil, err
		}
		if size < 0 {
			return nil, ErrNil
		}
		buf := make([]byte, size+2)
		if _, err := io.ReadFull(br, buf); err != nil {
			return nil, err
		}
		return string(buf[:size]), nil
	case '*':
		line, err := readLine(br)
		if err != nil {
			return nil, err
		}
		count, err := strconv.Atoi(line)
		if err != nil {
			return nil, err
		}
		if count < 0 {
			return nil, ErrNil
		}
		items := make([]any, 0, count)
		for i := 0; i < count; i++ {
			item, err := readReply(br)
			if err != nil {
				if errors.Is(err, ErrNil) {
					items = append(items, nil)
					continue
				}
				return nil, err
			}
			items = append(items, item)
		}
		return items, nil
	}
	return nil, fmt.Errorf("redis: unknown reply prefix %q", prefix)
}

// readLine 读到 CRLF
func readLine(br *bufio.Reader) (string, error) {
	line, err := br.ReadString('\n')
	if err != nil {
		return "", err
	}
	return strings.TrimSuffix(strings.TrimSuffix(line, "\n"), "\r"), nil
}
