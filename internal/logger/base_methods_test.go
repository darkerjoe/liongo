// +----------------------------------------------------------------------
// | darkerjoe [ TheNightGaveMeBlackEyes,ButIUseThemToSearchForLight ]
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Author: darkerjoe <xujoehall@gmail.com> | <gzxuchao@163.com>
// +----------------------------------------------------------------------
// | Description: Logger base methods, sampling and line counting tests
// +----------------------------------------------------------------------
package logger

import (
	"bytes"
	"context"
	"log/slog"
	"testing"
)

func TestLoggerBaseMethods(t *testing.T) {
	lg := NewFile(context.Background(), map[string]any{
		"level": "trace", "content_type": "text", "path": t.TempDir(), "interval": 0,
	})
	if lg == nil {
		t.Fatal("NewFile returned nil")
	}
	if lg.Log() == nil {
		t.Fatal("Log should return a slog logger")
	}
	if !lg.Record("info", "record-info") {
		t.Fatal("valid level should be recorded")
	}
	if lg.Record("not-a-level", "ignored") {
		t.Fatal("unknown level should be rejected")
	}
	if lg.HookDropped() != 0 {
		t.Fatalf("unexpected dropped hooks=%d", lg.HookDropped())
	}
	lg.Trace("trace")
	lg.Debug("debug")
	lg.Info("info")
	lg.Notice("notice")
	lg.Warn("warn")
	lg.Error("error")
	lg.Fatal("fatal")
	lg.Emergency("emergency")

	// Exercise the embedded base methods that the concrete drivers override.
	lg.base.Info("base-info")
	if err := lg.base.Write(); err != nil {
		t.Fatalf("base Write error=%v", err)
	}
	if err := lg.base.Close(); err != nil {
		t.Fatalf("base Close error=%v", err)
	}
	if err := lg.Close(); err != nil {
		t.Fatalf("File Close error=%v", err)
	}

	lg.AddHook(nil)
}

func TestLoggerSamplingAndCountLine(t *testing.T) {
	lg := NewFile(context.Background(), map[string]any{"path": t.TempDir(), "interval": 0})
	defer lg.Close()
	lg.sampleRate = 0
	if !lg.shouldSample(slog.LevelInfo) {
		t.Fatal("sampleRate 0 should keep every record")
	}
	lg.sampleRate = 100
	if !lg.shouldSample(slog.LevelInfo) {
		t.Fatal("sampleRate 100 should keep every record")
	}
	lg.sampleRate = 50
	if !lg.shouldSample(slog.LevelError) {
		t.Fatal("error level should bypass sampling")
	}
	_ = lg.shouldSample(slog.LevelInfo)

	if got := lg.countLine(*bytes.NewBufferString("a\nb")); got != 2 {
		t.Fatalf("countLine=%d, want 2", got)
	}
	if got := lg.countLine(*bytes.NewBufferString("a\nb\n")); got != 2 {
		t.Fatalf("countLine trailing newline=%d, want 2", got)
	}
	if got := lg.countLine(*bytes.NewBuffer(nil)); got != 0 {
		t.Fatalf("countLine empty=%d, want 0", got)
	}
}
