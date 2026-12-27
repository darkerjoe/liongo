// +----------------------------------------------------------------------
// | darkerjoe [ TheNightGaveMeBlackEyes,ButIUseThemToSearchForLight ]
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Author: darkerjoe <xujoehall@gmail.com> | <gzxuchao@163.com>
// +----------------------------------------------------------------------
// | Description: Email notifier configuration and SMTP delivery tests
// +----------------------------------------------------------------------
package email

import (
	"bufio"
	"context"
	"fmt"
	"net"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/darkerjoe/liongo/core"
)

func TestEmailNewValidation(t *testing.T) {
	if _, err := New(nil); err == nil || !strings.Contains(err.Error(), "host and port are required") {
		t.Fatalf("nil config error=%v", err)
	}
	if _, err := New(map[string]any{"host": "smtp.example.com"}); err == nil || !strings.Contains(err.Error(), "host and port are required") {
		t.Fatalf("missing port error=%v", err)
	}
	if _, err := New(map[string]any{"host": "smtp.example.com", "port": "25"}); err == nil || !strings.Contains(err.Error(), "from is required") {
		t.Fatalf("missing from error=%v", err)
	}
	notifier, err := New(map[string]any{
		"host": "smtp.example.com", "port": "25", "from": "from@example.com",
		"passwd": "secret", "timeout": 0,
	})
	if err != nil {
		t.Fatal(err)
	}
	email := notifier.(*Email)
	if email.Channel() != "email" || email.opts.Password != "secret" || email.opts.Timeout != 5 {
		t.Fatalf("email=%+v", email.opts)
	}
	if _, err := New(map[string]any{"host": []int{1}, "port": "25"}); err == nil {
		t.Fatal("invalid configuration type should fail")
	}
}

func TestEmailSendEmptyRecipient(t *testing.T) {
	notifier, err := New(map[string]any{"host": "127.0.0.1", "port": "1", "from": "from@example.com"})
	if err != nil {
		t.Fatal(err)
	}
	if err := notifier.Send(context.Background(), core.Message{Body: "hello"}); err == nil || !strings.Contains(err.Error(), "recipient is empty") {
		t.Fatalf("empty recipient error=%v", err)
	}
}

type smtpSink struct {
	mu       sync.Mutex
	messages []string
	conns    int
}

func startSMTPServer(t *testing.T) (string, string, *smtpSink) {
	t.Helper()
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = listener.Close() })
	sink := &smtpSink{}
	go func() {
		for {
			conn, err := listener.Accept()
			if err != nil {
				return
			}
			sink.mu.Lock()
			sink.conns++
			sink.mu.Unlock()
			go handleSMTP(conn, sink)
		}
	}()
	host, port, err := net.SplitHostPort(listener.Addr().String())
	if err != nil {
		t.Fatal(err)
	}
	return host, port, sink
}

func handleSMTP(conn net.Conn, sink *smtpSink) {
	defer conn.Close()
	_ = conn.SetDeadline(time.Now().Add(5 * time.Second))
	reader := bufio.NewReader(conn)
	_, _ = fmt.Fprint(conn, "220 localhost ESMTP\r\n")
	inData := false
	var message strings.Builder
	for {
		line, err := reader.ReadString('\n')
		if err != nil {
			return
		}
		if inData {
			if strings.TrimRight(line, "\r\n") == "." {
				sink.mu.Lock()
				sink.messages = append(sink.messages, message.String())
				sink.mu.Unlock()
				message.Reset()
				inData = false
				_, _ = fmt.Fprint(conn, "250 OK\r\n")
				continue
			}
			message.WriteString(line)
			continue
		}
		command := strings.ToUpper(strings.TrimSpace(line))
		switch {
		case strings.HasPrefix(command, "EHLO"):
			_, _ = fmt.Fprint(conn, "250-localhost\r\n250 AUTH PLAIN\r\n")
		case strings.HasPrefix(command, "HELO"):
			_, _ = fmt.Fprint(conn, "250 localhost\r\n")
		case strings.HasPrefix(command, "AUTH"):
			_, _ = fmt.Fprint(conn, "235 Authentication successful\r\n")
		case strings.HasPrefix(command, "MAIL FROM"):
			_, _ = fmt.Fprint(conn, "250 OK\r\n")
		case strings.HasPrefix(command, "RCPT TO"):
			_, _ = fmt.Fprint(conn, "250 OK\r\n")
		case command == "DATA":
			inData = true
			_, _ = fmt.Fprint(conn, "354 End data with <CR><LF>.<CR><LF>\r\n")
		case command == "QUIT":
			_, _ = fmt.Fprint(conn, "221 Bye\r\n")
			return
		default:
			_, _ = fmt.Fprint(conn, "250 OK\r\n")
		}
	}
}

func TestEmailSendSuccess(t *testing.T) {
	host, port, sink := startSMTPServer(t)
	notifier, err := New(map[string]any{
		"host": host, "port": port, "from": "from@example.com", "password": "secret",
		"to": []any{"config@example.com"}, "timeout": 5,
	})
	if err != nil {
		t.Fatal(err)
	}
	if err := notifier.Send(context.Background(), core.Message{Body: "plain body"}); err != nil {
		t.Fatal(err)
	}
	if err := notifier.Send(context.Background(), core.Message{
		To: []string{"override@example.com"}, Subject: "Hello", Body: "<b>html</b>", Format: "html",
	}); err != nil {
		t.Fatal(err)
	}
	sink.mu.Lock()
	defer sink.mu.Unlock()
	if len(sink.messages) != 2 {
		t.Fatalf("messages=%d", len(sink.messages))
	}
	first := sink.messages[0]
	if !strings.Contains(first, "To: config@example.com") || !strings.Contains(first, "Liongo Notification") || !strings.Contains(first, "text/plain") {
		t.Fatalf("first message=%q", first)
	}
	second := sink.messages[1]
	if !strings.Contains(second, "To: override@example.com") || !strings.Contains(second, "Subject: Hello") || !strings.Contains(second, "text/html") {
		t.Fatalf("second message=%q", second)
	}
}

func TestEmailSendFailurePaths(t *testing.T) {
	notifier, err := New(map[string]any{
		"host": "127.0.0.1", "port": "1", "from": "from@example.com",
		"to": []any{"to@example.com"}, "timeout": 1,
	})
	if err != nil {
		t.Fatal(err)
	}
	if err := notifier.Send(context.Background(), core.Message{Body: "hello"}); err == nil {
		t.Fatal("connection failure should be returned")
	}
	tlsNotifier, err := New(map[string]any{
		"host": "127.0.0.1", "port": "465", "from": "from@example.com",
		"to": []any{"to@example.com"}, "timeout": 1,
	})
	if err != nil {
		t.Fatal(err)
	}
	if err := tlsNotifier.Send(context.Background(), core.Message{Body: "hello"}); err == nil {
		t.Fatal("TLS connection failure should be returned")
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if err := notifier.Send(ctx, core.Message{Body: "hello"}); err == nil {
		t.Fatal("canceled context should fail")
	}
}
