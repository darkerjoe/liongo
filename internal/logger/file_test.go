// +----------------------------------------------------------------------
// | darkerjoe [ TheNightGaveMeBlackEyes,ButIUseThemToSearchForLight ]
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Author: darkerjoe <xujoehall@gmail.com> | <gzxuchao@163.com>
// +----------------------------------------------------------------------
// | Description: File 日志驱动单元测试
// +----------------------------------------------------------------------
package logger

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestFileLoggerWriteAndClose(t *testing.T) {
	dir := t.TempDir()

	lg := NewFile(context.Background(), map[string]any{
		"level":        "debug",
		"content_type": "json",
		"path":         dir,
		"interval":     50,
	})
	if lg == nil {
		t.Fatal("NewFile() 返回 nil")
	}

	lg.Info("hello-liongo", "k", "v")
	if err := lg.Write(); err != nil {
		t.Fatalf("Write() error: %v", err)
	}

	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatalf("ReadDir error: %v", err)
	}
	if len(entries) == 0 {
		t.Fatal("日志目录为空, 未落盘")
	}

	var content string
	for _, entry := range entries {
		data, err := os.ReadFile(filepath.Join(dir, entry.Name()))
		if err != nil {
			t.Fatalf("ReadFile error: %v", err)
		}
		content += string(data)
	}
	if !strings.Contains(content, "hello-liongo") {
		t.Fatalf("日志内容未包含标记, got: %q", content)
	}

	if err := lg.Flush(); err != nil {
		t.Fatalf("Flush() error: %v", err)
	}
	if err := lg.Close(); err != nil {
		t.Fatalf("Close() error: %v", err)
	}
}

func TestFileLoggerMaxBatch(t *testing.T) {
	dir := t.TempDir()
	lg := NewFile(context.Background(), map[string]any{
		"level":        "debug",
		"content_type": "text",
		"path":         dir,
		"interval":     0,
		"max_batch":    1,
	})
	defer lg.Close()

	// 达到阈值应立即刷新, 无需显式 Write
	lg.Info("batch-flush")

	entries, err := os.ReadDir(dir)
	if err != nil || len(entries) == 0 {
		t.Fatalf("max_batch 未触发落盘: %v", err)
	}
	data, _ := os.ReadFile(filepath.Join(dir, entries[0].Name()))
	if !strings.Contains(string(data), "batch-flush") {
		t.Errorf("文件内容 = %q", string(data))
	}
}

func TestEmailLoggerConstruct(t *testing.T) {
	// 仅验证可构造且不 panic(未配置 host 时 Send 会返回错误, 不发网络请求)
	lg := NewEmail(context.Background(), map[string]any{
		"level":    "error",
		"host":     "",
		"port":     "",
		"interval": 0,
	})
	if lg == nil {
		t.Fatal("NewEmail() 返回 nil")
	}
	if err := lg.Close(); err != nil {
		t.Fatalf("Close() error: %v", err)
	}
}
