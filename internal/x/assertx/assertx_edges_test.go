// +----------------------------------------------------------------------
// | darkerjoe [ TheNightGaveMeBlackEyes,ButIUseThemToSearchForLight ]
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Author: darkerjoe <xujoehall@gmail.com> | <gzxuchao@163.com>
// +----------------------------------------------------------------------
// | Description: assertx edge coverage
// +----------------------------------------------------------------------
package assertx

import (
	"bytes"
	"errors"
	"io"
	"strings"
	"testing"
)

func TestFuncWriteAnyEdges(t *testing.T) {
	if err := FuncWriteAny(&bytes.Buffer{}, nil); err != nil {
		t.Fatal(err)
	}
	var buf bytes.Buffer
	if err := FuncWriteAny(&buf, (*string)(nil)); err != nil {
		t.Fatal(err)
	}
	if buf.String() != "null" {
		t.Fatalf("nil pointer = %q", buf.String())
	}
	buf.Reset()
	text := "pointer"
	if err := FuncWriteAny(&buf, &text); err != nil || buf.String() != "pointer" {
		t.Fatalf("pointer = %q, %v", buf.String(), err)
	}
	for _, value := range []any{true, 42, uint(7), 1.5, complex(1, 2)} {
		buf.Reset()
		if err := FuncWriteAny(&buf, value); err != nil || buf.Len() == 0 {
			t.Fatalf("value %v: %q, %v", value, buf.String(), err)
		}
	}
	buf.Reset()
	if err := FuncWriteAny(&buf, errors.New("boom")); err != nil || buf.String() != "boom" {
		t.Fatalf("error = %q, %v", buf.String(), err)
	}
	buf.Reset()
	if err := FuncWriteAny(&buf, strings.NewReader("reader")); err != nil || buf.String() != "reader" {
		t.Fatalf("reader = %q, %v", buf.String(), err)
	}
	buf.Reset()
	if err := FuncWriteAny(&buf, io.Reader(strings.NewReader("nested"))); err != nil || buf.String() != "nested" {
		t.Fatalf("nested reader = %q, %v", buf.String(), err)
	}
}
