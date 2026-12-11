// +----------------------------------------------------------------------
// | darkerjoe [ TheNightGaveMeBlackEyes,ButIUseThemToSearchForLight ]
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Author: darkerjoe <xujoehall@gmail.com> | <gzxuchao@163.com>
// +----------------------------------------------------------------------
// | Description: 测试用极简 Redis 服务(仅 GET/SET/DEL/EXPIRE/PING/AUTH/SELECT)
// +----------------------------------------------------------------------

package redistest

import (
	"bufio"
	"fmt"
	"io"
	"net"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"
)

type item struct {
	value  string
	expire time.Time
}

// Server 测试用 Redis 服务
type Server struct {
	ln       net.Listener
	mu       sync.Mutex
	data     map[string]item
	Password string
	Addr     string

	// ClusterSlots CLUSTER SLOTS 的原始 RESP 回复; 非空时响应 CLUSTER 命令
	ClusterSlots string
	// Moved key -> 目标地址; 命中时返回 MOVED 重定向
	Moved map[string]string
	// Streams 简易 Stream 存储
	Streams map[string][]StreamEntry

	streamSeq int64
	conns     map[net.Conn]struct{}
	done      chan struct{}
	wg        sync.WaitGroup
}

// StreamEntry Stream 条目
type StreamEntry struct {
	ID     string
	Fields map[string]string
}

// Start 启动服务
func Start(tb testing.TB) *Server {
	tb.Helper()
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		tb.Fatalf("redistest: listen: %v", err)
	}
	server := &Server{
		ln:      ln,
		data:    make(map[string]item),
		Moved:   make(map[string]string),
		Streams: make(map[string][]StreamEntry),
		conns:   make(map[net.Conn]struct{}),
		done:    make(chan struct{}),
		Addr:    ln.Addr().String(),
	}
	server.wg.Add(1)
	go server.accept()
	return server
}

// Close 关闭服务
func (s *Server) Close() {
	select {
	case <-s.done:
		return
	default:
		close(s.done)
	}
	_ = s.ln.Close()
	// 关闭所有活动连接, 否则阻塞在读上的连接会让 wg.Wait 永久等待
	s.mu.Lock()
	for nc := range s.conns {
		_ = nc.Close()
	}
	s.mu.Unlock()
	s.wg.Wait()
}

// Set 预置一个键
func (s *Server) Set(key, value string, ttl time.Duration) {
	s.mu.Lock()
	defer s.mu.Unlock()
	entry := item{value: value}
	if ttl > 0 {
		entry.expire = time.Now().Add(ttl)
	}
	s.data[key] = entry
}

// Get 读取一个键
func (s *Server) Get(key string) (string, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	entry, ok := s.data[key]
	if !ok {
		return "", false
	}
	if !entry.expire.IsZero() && time.Now().After(entry.expire) {
		delete(s.data, key)
		return "", false
	}
	return entry.value, true
}

func (s *Server) accept() {
	defer s.wg.Done()
	for {
		nc, err := s.ln.Accept()
		if err != nil {
			return
		}
		s.wg.Add(1)
		go func() {
			defer s.wg.Done()
			s.mu.Lock()
			s.conns[nc] = struct{}{}
			s.mu.Unlock()
			defer func() {
				s.mu.Lock()
				delete(s.conns, nc)
				s.mu.Unlock()
			}()
			defer nc.Close()
			s.serveConn(nc)
		}()
	}
}

func (s *Server) serveConn(nc net.Conn) {
	br := bufio.NewReader(nc)
	bw := bufio.NewWriter(nc)
	for {
		args, err := readCommand(br)
		if err != nil {
			return
		}
		if len(args) == 0 {
			continue
		}
		reply := s.dispatch(args)
		_, _ = bw.WriteString(reply)
		if err := bw.Flush(); err != nil {
			return
		}
	}
}

// AddStream 预置一条 Stream 消息
func (s *Server) AddStream(key string, fields map[string]string) string {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.streamSeq++
	id := fmt.Sprintf("%d-0", s.streamSeq)
	s.Streams[key] = append(s.Streams[key], StreamEntry{ID: id, Fields: fields})
	return id
}

func (s *Server) dispatch(args []string) string {
	cmd := strings.ToUpper(args[0])
	// MOVED 重定向优先
	if len(args) >= 2 && cmd != "CLUSTER" {
		s.mu.Lock()
		target, moved := s.Moved[args[1]]
		s.mu.Unlock()
		if moved {
			return "-MOVED 0 " + target + "\r\n"
		}
	}
	switch cmd {
	case "PING":
		return "+PONG\r\n"
	case "CLUSTER":
		if s.ClusterSlots != "" {
			return s.ClusterSlots
		}
		return "-ERR cluster support disabled\r\n"
	case "XADD":
		// XADD key * field value ...
		if len(args) < 5 {
			return "-ERR wrong number of arguments\r\n"
		}
		fields := make(map[string]string)
		for i := 3; i+1 < len(args); i += 2 {
			fields[args[i]] = args[i+1]
		}
		s.mu.Lock()
		s.streamSeq++
		id := fmt.Sprintf("%d-0", s.streamSeq)
		s.Streams[args[1]] = append(s.Streams[args[1]], StreamEntry{ID: id, Fields: fields})
		s.mu.Unlock()
		return fmt.Sprintf("$%d\r\n%s\r\n", len(id), id)
	case "XGROUP":
		return "+OK\r\n"
	case "XREADGROUP":
		streamKey := args[len(args)-2]
		want := args[len(args)-1]
		s.mu.Lock()
		entries := s.Streams[streamKey]
		if want != ">" {
			entries = nil
		}
		s.Streams[streamKey] = nil
		s.mu.Unlock()
		if len(entries) == 0 {
			return "*-1\r\n"
		}
		var builder strings.Builder
		builder.WriteString("*1\r\n")
		fmt.Fprintf(&builder, "*2\r\n$%d\r\n%s\r\n", len(streamKey), streamKey)
		fmt.Fprintf(&builder, "*%d\r\n", len(entries))
		for _, entry := range entries {
			fmt.Fprintf(&builder, "*2\r\n$%d\r\n%s\r\n", len(entry.ID), entry.ID)
			fmt.Fprintf(&builder, "*%d\r\n", len(entry.Fields)*2)
			for field, value := range entry.Fields {
				fmt.Fprintf(&builder, "$%d\r\n%s\r\n$%d\r\n%s\r\n", len(field), field, len(value), value)
			}
		}
		return builder.String()
	case "XACK":
		if len(args) < 3 {
			return ":0\r\n"
		}
		return fmt.Sprintf(":%d\r\n", len(args)-3)
	case "AUTH":
		if s.Password == "" || (len(args) > 1 && args[1] == s.Password) {
			return "+OK\r\n"
		}
		return "-ERR invalid password\r\n"
	case "SELECT":
		return "+OK\r\n"
	case "GET":
		if len(args) < 2 {
			return "-ERR wrong number of arguments\r\n"
		}
		s.mu.Lock()
		entry, ok := s.data[args[1]]
		expired := !entry.expire.IsZero() && time.Now().After(entry.expire)
		if expired {
			delete(s.data, args[1])
		}
		s.mu.Unlock()
		if !ok || expired {
			return "$-1\r\n"
		}
		return fmt.Sprintf("$%d\r\n%s\r\n", len(entry.value), entry.value)
	case "SET":
		if len(args) < 3 {
			return "-ERR wrong number of arguments\r\n"
		}
		entry := item{value: args[2]}
		if len(args) >= 5 && strings.ToUpper(args[3]) == "EX" {
			seconds, _ := strconv.Atoi(args[4])
			entry.expire = time.Now().Add(time.Duration(seconds) * time.Second)
		}
		s.mu.Lock()
		s.data[args[1]] = entry
		s.mu.Unlock()
		return "+OK\r\n"
	case "DEL":
		count := 0
		s.mu.Lock()
		for _, key := range args[1:] {
			if _, ok := s.data[key]; ok {
				delete(s.data, key)
				count++
			}
		}
		s.mu.Unlock()
		return fmt.Sprintf(":%d\r\n", count)
	case "EXPIRE":
		if len(args) < 3 {
			return "-ERR wrong number of arguments\r\n"
		}
		seconds, _ := strconv.Atoi(args[2])
		s.mu.Lock()
		entry, ok := s.data[args[1]]
		if ok {
			entry.expire = time.Now().Add(time.Duration(seconds) * time.Second)
			s.data[args[1]] = entry
		}
		s.mu.Unlock()
		if !ok {
			return ":0\r\n"
		}
		return ":1\r\n"
	}
	return "-ERR unknown command\r\n"
}

// readCommand 解析 RESP 数组
func readCommand(br *bufio.Reader) ([]string, error) {
	prefix, err := br.ReadByte()
	if err != nil {
		return nil, err
	}
	if prefix != '*' {
		return nil, io.ErrUnexpectedEOF
	}
	line, err := readLine(br)
	if err != nil {
		return nil, err
	}
	count, err := strconv.Atoi(line)
	if err != nil {
		return nil, err
	}
	args := make([]string, 0, count)
	for i := 0; i < count; i++ {
		mark, err := br.ReadByte()
		if err != nil {
			return nil, err
		}
		if mark != '$' {
			return nil, io.ErrUnexpectedEOF
		}
		line, err := readLine(br)
		if err != nil {
			return nil, err
		}
		size, err := strconv.Atoi(line)
		if err != nil {
			return nil, err
		}
		buf := make([]byte, size+2)
		if _, err := io.ReadFull(br, buf); err != nil {
			return nil, err
		}
		args = append(args, string(buf[:size]))
	}
	return args, nil
}

func readLine(br *bufio.Reader) (string, error) {
	line, err := br.ReadString('\n')
	if err != nil {
		return "", err
	}
	return strings.TrimSuffix(strings.TrimSuffix(line, "\n"), "\r"), nil
}
