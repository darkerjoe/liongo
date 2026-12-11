// +----------------------------------------------------------------------
// | darkerjoe [ TheNightGaveMeBlackEyes,ButIUseThemToSearchForLight ]
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Author: darkerjoe <xujoehall@gmail.com> | <gzxuchao@163.com>
// +----------------------------------------------------------------------
// | Description: envx 环境变量工具测试
// +----------------------------------------------------------------------

package envx

import (
	"testing"
	"time"
)

func TestStringAndLookup(t *testing.T) {
	t.Setenv("ENVX_STR", "value")
	if got := String("ENVX_STR", "def"); got != "value" {
		t.Errorf("String = %q", got)
	}
	if got := String("ENVX_MISSING", "def"); got != "def" {
		t.Errorf("缺省值 = %q", got)
	}

	t.Setenv("ENVX_EMPTY", "")
	if got := String("ENVX_EMPTY", "def"); got != "def" {
		t.Errorf("空值应回落默认值, got %q", got)
	}
	if value, ok := Lookup("ENVX_EMPTY"); !ok || value != "" {
		t.Errorf("Lookup 应区分空值与未设置: %q %v", value, ok)
	}
	if _, ok := Lookup("ENVX_NOT_SET_AT_ALL"); ok {
		t.Error("未设置时 Lookup 应返回 false")
	}
}

func TestIntBoolDuration(t *testing.T) {
	t.Setenv("ENVX_INT", "42")
	if got := Int("ENVX_INT", 0); got != 42 {
		t.Errorf("Int = %d", got)
	}
	t.Setenv("ENVX_INT_BAD", "abc")
	if got := Int("ENVX_INT_BAD", 7); got != 7 {
		t.Errorf("非法整数应回落默认值, got %d", got)
	}

	t.Setenv("ENVX_BOOL", "YES")
	if !Bool("ENVX_BOOL", false) {
		t.Error("YES 应解析为 true")
	}
	t.Setenv("ENVX_BOOL2", "off")
	if Bool("ENVX_BOOL2", true) {
		t.Error("off 应解析为 false")
	}
	t.Setenv("ENVX_BOOL_BAD", "maybe")
	if !Bool("ENVX_BOOL_BAD", true) {
		t.Error("非法布尔应回落默认值")
	}

	t.Setenv("ENVX_DUR", "1500ms")
	if got := Duration("ENVX_DUR", time.Second); got != 1500*time.Millisecond {
		t.Errorf("Duration = %v", got)
	}
	t.Setenv("ENVX_DUR_BAD", "soon")
	if got := Duration("ENVX_DUR_BAD", time.Second); got != time.Second {
		t.Errorf("非法时长应回落默认值, got %v", got)
	}
}

func TestSetUnset(t *testing.T) {
	if err := Set("ENVX_TMP_KEY", "v"); err != nil {
		t.Fatal(err)
	}
	if got := String("ENVX_TMP_KEY", ""); got != "v" {
		t.Errorf("Set 后 = %q", got)
	}
	if err := Unset("ENVX_TMP_KEY"); err != nil {
		t.Fatal(err)
	}
	if _, ok := Lookup("ENVX_TMP_KEY"); ok {
		t.Error("Unset 后应不存在")
	}
}
