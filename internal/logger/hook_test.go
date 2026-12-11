// +----------------------------------------------------------------------
// | darkerjoe [ TheNightGaveMeBlackEyes,ButIUseThemToSearchForLight ]
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Author: darkerjoe <xujoehall@gmail.com> | <gzxuchao@163.com>
// +----------------------------------------------------------------------
// | Description: 日志钩子测试
// +----------------------------------------------------------------------

package logger

import (
	"context"
	"testing"
	"time"
)

type fakeHook struct {
	ch chan string
}

func (h *fakeHook) Name() string { return "fake" }
func (h *fakeHook) OnRecord(level string, msg string, attrs map[string]any) {
	h.ch <- level + ":" + msg
}

func TestLoggerAddHook(t *testing.T) {
	dir := t.TempDir()
	lg := NewFile(context.Background(), map[string]any{
		"path":     dir,
		"interval": 0,
	})
	defer lg.Close()

	hook := &fakeHook{ch: make(chan string, 4)}
	lg.AddHook(hook)

	lg.Error("boom", "k", "v")

	select {
	case got := <-hook.ch:
		if got != "ERROR:boom" {
			t.Errorf("hook got %q, want ERROR:boom", got)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("钩子未被调用")
	}
}
