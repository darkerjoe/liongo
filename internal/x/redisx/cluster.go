// +----------------------------------------------------------------------
// | darkerjoe [ TheNightGaveMeBlackEyes,ButIUseThemToSearchForLight ]
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Author: darkerjoe <xujoehall@gmail.com> | <gzxuchao@163.com>
// +----------------------------------------------------------------------
// | Description: 零依赖 Redis Cluster 客户端(CRC16 分槽 + MOVED/ASK 重定向)
// +----------------------------------------------------------------------
package redisx

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"sync"
	"time"
)

const slotCount = 16384

// ClusterConfig 集群配置
type ClusterConfig struct {
	Addrs    []string      // 种子节点 host:port
	Password string        // AUTH 密码
	DB       int           // SELECT 库号(集群通常只能 0)
	Timeout  time.Duration // 单次命令超时
	MaxIdle  int           // 单节点空闲连接上限
}

// Cluster 集群客户端
type Cluster struct {
	cfg ClusterConfig

	mu    sync.RWMutex
	slots []string // [16384]节点地址, 空串表示未知
	nodes map[string]*Client
}

// NewCluster 创建集群客户端
func NewCluster(cfg ClusterConfig) *Cluster {
	if cfg.Timeout <= 0 {
		cfg.Timeout = 3 * time.Second
	}
	return &Cluster{
		cfg:   cfg,
		slots: make([]string, slotCount),
		nodes: make(map[string]*Client),
	}
}

// Close 关闭所有节点连接
func (c *Cluster) Close() error {
	c.mu.Lock()
	nodes := c.nodes
	c.nodes = make(map[string]*Client)
	c.mu.Unlock()
	for _, node := range nodes {
		_ = node.Close()
	}
	return nil
}

// Ping 探活(打第一个种子节点)
func (c *Cluster) Ping(ctx context.Context) error {
	if len(c.cfg.Addrs) == 0 {
		return errors.New("redis.cluster: addrs is empty")
	}
	reply, err := c.node(c.cfg.Addrs[0]).Do(ctx, "PING")
	if err != nil {
		return err
	}
	if str, ok := reply.(string); !ok || strings.ToUpper(str) != "PONG" {
		return fmt.Errorf("redis.cluster: unexpected ping reply %v", reply)
	}
	return nil
}

// Do 执行命令: 按 key 分槽, 遇 MOVED/ASK 自动重定向
func (c *Cluster) Do(ctx context.Context, args ...any) (any, error) {
	if len(args) == 0 {
		return nil, errors.New("redis.cluster: empty command")
	}
	if err := c.ensureSlots(ctx); err != nil {
		return nil, err
	}

	slot, addr := c.route(args)
	reply, err := c.node(addr).Do(ctx, args...)
	if err == nil {
		return reply, nil
	}

	// MOVED/ASK 重定向, 最多重试两次
	for attempt := 0; attempt < 2; attempt++ {
		redirect, ok := err.(RedisError)
		if !ok {
			return nil, err
		}
		kind, target, targetSlot, ok := parseRedirect(string(redirect))
		if !ok {
			return nil, err
		}
		if kind == "MOVED" {
			c.setSlot(targetSlot, target)
			reply, err = c.node(target).Do(ctx, args...)
		} else {
			// ASK: 先发 ASKING, 再发原命令, 不更新槽位
			client := c.node(target)
			if _, askErr := client.Do(ctx, "ASKING"); askErr != nil {
				return nil, askErr
			}
			reply, err = client.Do(ctx, args...)
		}
		if err == nil {
			return reply, nil
		}
	}
	_ = slot
	return nil, err
}

// route 返回 key 对应槽位与节点地址
// route 返回命令 key 对应槽位与节点地址
func (c *Cluster) route(args []any) (int, string) {
	key := commandKey(args)
	if key == "" {
		return 0, c.anyNode()
	}
	slot := Slot(key)
	c.mu.RLock()
	addr := c.slots[slot]
	c.mu.RUnlock()
	if addr == "" {
		return slot, c.anyNode()
	}
	return slot, addr
}

// commandKey 提取命令中参与分槽的 key
// 多数命令 key 在下标 1, XGROUP/XREADGROUP 等需按位置解析
func commandKey(args []any) string {
	if len(args) < 2 {
		return ""
	}
	command := strings.ToUpper(toString(args[0]))
	switch command {
	case "XGROUP", "XINFO":
		// XGROUP CREATE <key> ... / XINFO STREAM <key>
		if len(args) > 2 {
			return toString(args[2])
		}
		if len(args) > 1 {
			return toString(args[1])
		}
	case "XREADGROUP", "XREAD":
		for i, arg := range args {
			if strings.ToUpper(toString(arg)) == "STREAMS" && i+1 < len(args) {
				return toString(args[i+1])
			}
		}
	case "EVAL", "EVALSHA":
		// 脚本 key 数量由参数指定, 取第 4 个参数起
		if len(args) > 3 {
			return toString(args[3])
		}
	}
	return toString(args[1])
}

// anyNode 返回第一个种子节点
func (c *Cluster) anyNode() string {
	if len(c.cfg.Addrs) == 0 {
		return ""
	}
	return c.cfg.Addrs[0]
}

// node 取得(或创建)节点客户端
func (c *Cluster) node(addr string) *Client {
	c.mu.Lock()
	defer c.mu.Unlock()
	if client, ok := c.nodes[addr]; ok {
		return client
	}
	client := New(Config{
		Addr:     addr,
		Password: c.cfg.Password,
		DB:       c.cfg.DB,
		Timeout:  c.cfg.Timeout,
		MaxIdle:  c.cfg.MaxIdle,
	})
	c.nodes[addr] = client
	return client
}

// setSlot 更新槽位映射
func (c *Cluster) setSlot(slot int, addr string) {
	if slot < 0 || slot >= slotCount {
		return
	}
	c.mu.Lock()
	c.slots[slot] = addr
	c.mu.Unlock()
}

// ensureSlots 首次调用时拉取槽位表
func (c *Cluster) ensureSlots(ctx context.Context) error {
	c.mu.RLock()
	ready := c.slots[0] != ""
	c.mu.RUnlock()
	if ready {
		return nil
	}
	return c.refreshSlots(ctx)
}

// refreshSlots 从种子节点拉取 CLUSTER SLOTS
func (c *Cluster) refreshSlots(ctx context.Context) error {
	if len(c.cfg.Addrs) == 0 {
		return errors.New("redis.cluster: addrs is empty")
	}
	var lastErr error
	for _, seed := range c.cfg.Addrs {
		reply, err := c.node(seed).Do(ctx, "CLUSTER", "SLOTS")
		if err != nil {
			lastErr = err
			continue
		}
		ranges, ok := reply.([]any)
		if !ok {
			lastErr = fmt.Errorf("redis.cluster: unexpected slots reply %T", reply)
			continue
		}
		for _, item := range ranges {
			entry, ok := item.([]any)
			if !ok || len(entry) < 3 {
				continue
			}
			start, ok1 := entry[0].(int64)
			end, ok2 := entry[1].(int64)
			nodeInfo, ok3 := entry[2].([]any)
			if !ok1 || !ok2 || !ok3 || len(nodeInfo) < 2 {
				continue
			}
			ip, _ := nodeInfo[0].(string)
			port, _ := nodeInfo[1].(int64)
			addr := ip + ":" + strconv.FormatInt(port, 10)
			for slot := int(start); slot <= int(end) && slot < slotCount; slot++ {
				if slot >= 0 {
					c.setSlot(slot, addr)
				}
			}
		}
		if c.slots[0] != "" {
			return nil
		}
	}
	if lastErr == nil {
		lastErr = errors.New("redis.cluster: no slot information returned")
	}
	return lastErr
}

// Slot 计算 key 的槽位(支持 {hash tag})
func Slot(key string) int {
	if start := strings.IndexByte(key, '{'); start >= 0 {
		if end := strings.IndexByte(key[start+1:], '}'); end > 0 {
			key = key[start+1 : start+1+end]
		}
	}
	return int(crc16([]byte(key)) % slotCount)
}

// crc16 CCITT(XModem)
func crc16(data []byte) uint16 {
	var crc uint16
	for _, item := range data {
		crc ^= uint16(item) << 8
		for i := 0; i < 8; i++ {
			if crc&0x8000 != 0 {
				crc = (crc << 1) ^ 0x1021
			} else {
				crc <<= 1
			}
		}
	}
	return crc
}

// parseRedirect 解析 "MOVED 1234 host:port" / "ASK 1234 host:port"
func parseRedirect(text string) (kind, addr string, slot int, ok bool) {
	parts := strings.Fields(text)
	if len(parts) != 3 {
		return "", "", 0, false
	}
	kind = strings.ToUpper(parts[0])
	if kind != "MOVED" && kind != "ASK" {
		return "", "", 0, false
	}
	slot, err := strconv.Atoi(parts[1])
	if err != nil {
		return "", "", 0, false
	}
	return kind, parts[2], slot, true
}

// toString 命令参数转字符串
func toString(value any) string {
	switch item := value.(type) {
	case string:
		return item
	case []byte:
		return string(item)
	}
	return fmt.Sprint(value)
}
