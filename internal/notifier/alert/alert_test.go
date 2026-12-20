// +----------------------------------------------------------------------
// | darkerjoe [ TheNightGaveMeBlackEyes,ButIUseThemToSearchForLight ]
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Author: darkerjoe <xujoehall@gmail.com> | <gzxuchao@163.com>
// +----------------------------------------------------------------------
// | Description: 日志告警适配器测试
// +----------------------------------------------------------------------

package alert

import (
	"context"
	"strings"
	"sync"
	"testing"

	"github.com/darkerjoe/liongo/v8/core"
)

type fakeNotifier struct {
	mu   sync.Mutex
	sent []core.Message
}

func (f *fakeNotifier) Channel() string { return "fake" }
func (f *fakeNotifier) Send(ctx context.Context, msg core.Message) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.sent = append(f.sent, msg)
	return nil
}

func TestAlertMinLevel(t *testing.T) {
	fake := &fakeNotifier{}
	hook := New(fake, Options{MinLevel: "ERROR"})

	hook.OnRecord("INFO", "ignore me", nil)
	if len(fake.sent) != 0 {
		t.Fatal("INFO 低于 ERROR, 不应发送")
	}

	hook.OnRecord("ERROR", "boom", map[string]any{"path": "/x"})
	if len(fake.sent) != 1 {
		t.Fatalf("sent = %d, want 1", len(fake.sent))
	}
	if !strings.Contains(fake.sent[0].Body, "boom") {
		t.Errorf("body = %q", fake.sent[0].Body)
	}
	if !strings.Contains(fake.sent[0].Subject, "ERROR") {
		t.Errorf("subject = %q", fake.sent[0].Subject)
	}
}

func TestAlertFatalAlwaysSend(t *testing.T) {
	fake := &fakeNotifier{}
	hook := New(fake, Options{MinLevel: "EMERGENCY"})
	hook.OnRecord("FATAL", "fatal", nil)
	if len(fake.sent) != 0 {
		t.Fatal("FATAL 低于 EMERGENCY, 不应发送")
	}
	hook.OnRecord("EMERGENCY", "emergency", nil)
	if len(fake.sent) != 1 {
		t.Fatal("EMERGENCY 应发送")
	}
}
