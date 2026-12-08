package local

import (
	"strings"
	"testing"

	"github.com/darkerjoe/liongo/core"
)

func BenchmarkLocalPutGet(b *testing.B) {
	fs, err := New(map[string]any{"root": b.TempDir()})
	if err != nil {
		b.Fatal(err)
	}
	for i := 0; i < b.N; i++ {
		if _, err := fs.Put("bench.txt", strings.NewReader("benchmark"), core.WithOverwrite()); err != nil {
			b.Fatal(err)
		}
		if _, err := fs.ReadFile("bench.txt"); err != nil {
			b.Fatal(err)
		}
	}
}
