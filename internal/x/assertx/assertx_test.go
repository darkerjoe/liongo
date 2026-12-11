package assertx

import (
	"bytes"
	"strings"
	"testing"
	"time"
)

func TestFuncWriteAny(t *testing.T) {
	for _, test := range []struct {
		value any
		want  string
	}{
		{nil, "null"},
		{"text", "text"},
		{[]byte("bytes"), "bytes"},
		{time.Date(2026, 12, 11, 0, 0, 0, 0, time.UTC), "2026-12-11T00:00:00Z"},
		{map[string]any{"a": 1}, `{"a":1}`},
	} {
		var buffer bytes.Buffer
		if err := FuncWriteAny(&buffer, test.value); err != nil {
			t.Fatal(err)
		}
		if strings.TrimSpace(buffer.String()) != test.want {
			t.Fatalf("value=%v got=%q want=%q", test.value, buffer.String(), test.want)
		}
	}
}
