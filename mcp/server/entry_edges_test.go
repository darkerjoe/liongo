// +----------------------------------------------------------------------
// | darkerjoe [ TheNightGaveMeBlackEyes,ButIUseThemToSearchForLight ]
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Author: darkerjoe <xujoehall@gmail.com> | <gzxuchao@163.com>
// +----------------------------------------------------------------------
// | Description: MCP entry lifecycle, session and stdio edge tests
// +----------------------------------------------------------------------
package server

import (
	"context"
	"os"
	"strings"
	"testing"
	"time"
)

type mcpEntryApp struct {
	fakeProvider
	*fakeApp
}

func TestMCPEntryRunAndSessionEdges(t *testing.T) {
	if _, err := New(map[string]any{"transport": "invalid"}); err == nil || !strings.Contains(err.Error(), "unsupported transport") {
		t.Fatalf("invalid transport error=%v", err)
	}
	entryIface, err := New(map[string]any{"transport": "http", "addr": "127.0.0.1:0"})
	if err != nil {
		t.Fatal(err)
	}
	entry := entryIface.(*Entry)
	if entry.Name() != "mcp" {
		t.Fatalf("name=%q", entry.Name())
	}
	if err := entry.Run(context.Background(), &fakeApp{}); err == nil {
		t.Fatal("dispatcher without Provider should fail")
	}
	app := &mcpEntryApp{fakeApp: &fakeApp{}}
	cancelled, cancel := context.WithCancel(context.Background())
	cancel()
	if err := entry.Run(cancelled, app); err != nil {
		t.Fatalf("cancelled run error=%v", err)
	}
	badIface, err := New(map[string]any{"transport": "http", "addr": "bad addr"})
	if err != nil {
		t.Fatal(err)
	}
	if err := badIface.(*Entry).Run(context.Background(), app); err == nil {
		t.Fatal("invalid listen address should fail")
	}

	entry.opts.SessionTTL = time.Minute
	entry.opts.MaxSessions = 1
	entry.sessions = make(map[string]sessionEntry)
	first := entry.createSession()
	second := entry.createSession()
	if entry.sessionValid(first) {
		t.Fatal("oldest session should be evicted when MaxSessions is full")
	}
	if !entry.sessionValid(second) {
		t.Fatal("new session should be valid")
	}
	entry.removeSession(second)
	if entry.sessionValid(second) {
		t.Fatal("removed session should be invalid")
	}
	entry.removeSession("")
	expired := entry.createSession()
	entry.sessions[expired] = sessionEntry{expires: time.Now().Add(-time.Minute)}
	if entry.sessionValid(expired) {
		t.Fatal("expired session should be invalid")
	}
	if _, ok := entry.sessions[expired]; ok {
		t.Fatal("expired session should be deleted")
	}
}

func TestMCPEntryStdioEOFAndStringList(t *testing.T) {
	devNull, err := os.Open(os.DevNull)
	if err != nil {
		t.Fatal(err)
	}
	oldStdin := os.Stdin
	os.Stdin = devNull
	t.Cleanup(func() {
		os.Stdin = oldStdin
		_ = devNull.Close()
	})
	entry := &Entry{opts: Options{ServerName: "test", ServerVersion: "1.0.0"}, sessions: make(map[string]sessionEntry)}
	server := NewServer(&mcpEntryApp{fakeApp: &fakeApp{}}, fakeProvider{}, "test", "1.0.0")
	if err := entry.runStdio(context.Background(), server); err != nil {
		t.Fatalf("stdio EOF error=%v", err)
	}

	cases := []struct {
		name string
		in   any
		want []string
	}{
		{name: "string slice", in: []string{"a", "b"}, want: []string{"a", "b"}},
		{name: "any slice", in: []any{"a", 1, "b"}, want: []string{"a", "b"}},
		{name: "fields", in: "a b", want: []string{"a", "b"}},
		{name: "unsupported", in: 42, want: nil},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := stringList(tc.in)
			if len(got) != len(tc.want) {
				t.Fatalf("stringList=%v, want %v", got, tc.want)
			}
			for i := range got {
				if got[i] != tc.want[i] {
					t.Fatalf("stringList=%v, want %v", got, tc.want)
				}
			}
		})
	}
}
