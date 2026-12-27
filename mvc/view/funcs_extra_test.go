// +----------------------------------------------------------------------
// | darkerjoe [ TheNightGaveMeBlackEyes,ButIUseThemToSearchForLight ]
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Author: darkerjoe <xujoehall@gmail.com> | <gzxuchao@163.com>
// +----------------------------------------------------------------------
// | Description: builtin view function coverage
// +----------------------------------------------------------------------
package view_test

import (
	"html/template"
	"strings"
	"testing"
	"time"

	"github.com/darkerjoe/liongo/mvc/view"
)

func TestBuiltinStringAndLogicFunctions(t *testing.T) {
	funcs := view.BuiltinFuncMap()
	defaultFn := funcs["default"].(func(any, any) any)
	if defaultFn("", "fallback") != "fallback" || defaultFn("value", "fallback") != "value" {
		t.Fatal("default behavior mismatch")
	}
	if got := funcs["raw"].(func(any) template.HTML)("<b>x</b>"); got != template.HTML("<b>x</b>") {
		t.Fatalf("raw = %q", got)
	}
	if got := funcs["nl2br"].(func(any) template.HTML)("a\n<b>"); got != template.HTML("a<br/>&lt;b&gt;") {
		t.Fatalf("nl2br = %q", got)
	}
	substr := funcs["substr"].(func(any, int, int) string)
	if got := substr("abcdef", -2, 2); got != "ef" {
		t.Fatalf("substr negative = %q", got)
	}
	if got := substr("abcdef", 2, 99); got != "cdef" {
		t.Fatalf("substr overflow = %q", got)
	}
	if got := substr("abc", 9, 1); got != "" {
		t.Fatalf("substr out of range = %q", got)
	}
	if got := funcs["ucfirst"].(func(string) string)("hello"); got != "Hello" {
		t.Fatalf("ucfirst = %q", got)
	}
	if got := funcs["ucfirst"].(func(string) string)(""); got != "" {
		t.Fatalf("ucfirst empty = %q", got)
	}
	contains := funcs["contains"].(func(any, any) bool)
	if !contains("hello", "ell") || contains("hello", "zzz") || !contains([]string{"a", "b"}, "b") || contains(123, "1") {
		t.Fatalf("contains mismatch: string=%v miss=%v slice=%v scalar=%v", contains("hello", "ell"), contains("hello", "zzz"), contains([]string{"a", "b"}, "b"), contains(123, "1"))
	}
	if !funcs["hasprefix"].(func(string, string) bool)("prefix", "pre") ||
		!funcs["hassuffix"].(func(string, string) bool)("suffix", "fix") {
		t.Fatal("prefix/suffix behavior mismatch")
	}
	join := funcs["join"].(func(any, string) string)
	if got := join([]string{"a", "b"}, ","); got != "a,b" {
		t.Fatalf("join slice = %q", got)
	}
	if got := join("abc", ","); got != "abc" {
		t.Fatalf("join scalar = %q", got)
	}
	if got := funcs["strlen"].(func(string) int)("你好"); got != 2 {
		t.Fatalf("strlen unicode = %d", got)
	}
	empty := funcs["empty"].(func(any) bool)
	for _, value := range []any{nil, "", []int{}, map[string]int{}, false, 0, uint(0), 0.0} {
		if !empty(value) {
			t.Fatalf("empty(%#v) = false", value)
		}
	}
	if empty("x") || !funcs["notempty"].(func(any) bool)("x") {
		t.Fatal("notempty behavior mismatch")
	}
	isset := funcs["isset"].(func(any, any) bool)
	if !isset(map[string]int{"a": 1}, "a") || isset(map[string]int{"a": 1}, "b") || isset(map[int]string{1: "a"}, "1") || isset(nil, "a") {
		t.Fatal("isset behavior mismatch")
	}
	pointer := &struct{}{}
	if !isset(pointer, "x") || !isset(&pointer, "x") {
		t.Fatal("pointer isset behavior mismatch")
	}
	if !funcs["in"].(func(any, any) bool)("b", []string{"a", "b"}) {
		t.Fatal("in behavior mismatch")
	}
	if !funcs["between"].(func(any, any, any) bool)("5", 1, 10) || funcs["between"].(func(any, any, any) bool)(11, 1, 10) {
		t.Fatal("between behavior mismatch")
	}
	if funcs["ternary"].(func(bool, any, any) any)(true, "a", "b") != "a" ||
		funcs["ternary"].(func(bool, any, any) any)(false, "a", "b") != "b" {
		t.Fatal("ternary behavior mismatch")
	}
}

func TestBuiltinEncodingAndMathFunctions(t *testing.T) {
	funcs := view.BuiltinFuncMap()
	date := funcs["date"].(func(string, any) string)
	tm := time.Date(2026, 12, 28, 10, 30, 0, 0, time.UTC)
	if got := date("2006-01-02", tm); got != "2026-12-28" {
		t.Fatalf("date time = %q", got)
	}
	if got := date("2006-01-02", &tm); got != "2026-12-28" {
		t.Fatalf("date pointer = %q", got)
	}
	if got := date("2006-01-02", int64(0)); !strings.HasPrefix(got, "1970-01-01") && !strings.HasPrefix(got, "1969-12-31") {
		t.Fatalf("date unix = %q", got)
	}
	if got := date("2006-01-02", "2026-12-28"); got != "2026-12-28" {
		t.Fatalf("date string = %q", got)
	}
	if got := date("2006-01-02", "not-a-date"); got != "not-a-date" {
		t.Fatalf("date invalid = %q", got)
	}
	if got := date("2006", struct{}{}); got != "{}" {
		t.Fatalf("date default = %q", got)
	}
	if funcs["now"].(func() time.Time)().IsZero() || funcs["timestamp"].(func() int64)() <= 0 {
		t.Fatal("time functions returned zero")
	}
	if got := funcs["number_format"].(func(any, int) string)(12.345, 2); got != "12.35" {
		t.Fatalf("number_format = %q", got)
	}
	if got := funcs["json"].(func(any) string)(map[string]int{"a": 1}); got != `{"a":1}` {
		t.Fatalf("json = %q", got)
	}
	if got := funcs["json"].(func(any) string)(make(chan int)); got != "" {
		t.Fatalf("json error = %q", got)
	}
	if got := funcs["base64"].(func(string) string)("x"); got != "eA==" {
		t.Fatalf("base64 = %q", got)
	}
	if len(funcs["md5"].(func(string) string)("x")) != 32 || len(funcs["sha1"].(func(string) string)("x")) != 40 {
		t.Fatal("hash length mismatch")
	}
	math := funcs
	if math["sub"].(func(any, any) int64)(5, 2) != 3 ||
		math["mul"].(func(any, any) int64)(3, 4) != 12 ||
		math["div"].(func(any, any) int64)(9, 2) != 4 ||
		math["div"].(func(any, any) int64)(9, 0) != 0 ||
		math["mod"].(func(any, any) int64)(9, 4) != 1 ||
		math["mod"].(func(any, any) int64)(9, 0) != 0 {
		t.Fatal("integer math mismatch")
	}
	if math["round"].(func(any, int) float64)(1.26, 1) != 1.3 ||
		math["floor"].(func(any) float64)(1.9) != 1 ||
		math["ceil"].(func(any) float64)(1.1) != 2 ||
		math["ceil"].(func(any) float64)(2) != 2 {
		t.Fatal("float math mismatch")
	}
	if math["max"].(func(any, any) int64)("10", 2) != 10 || math["min"].(func(any, any) int64)("10", 2) != 2 {
		t.Fatal("min/max mismatch")
	}
	if math["add"].(func(any, any) int64)(" 7 ", 1.9) != 8 {
		t.Fatal("string/numeric conversion mismatch")
	}
}

func TestMergeFuncMapOverride(t *testing.T) {
	merged := view.MergeFuncMap(template.FuncMap{"upper": func(string) string { return "custom" }})
	if got := merged["upper"].(func(string) string)("x"); got != "custom" {
		t.Fatalf("custom override = %q", got)
	}
	if _, ok := merged["default"]; !ok {
		t.Fatal("builtin functions missing")
	}
}
