// +----------------------------------------------------------------------
// | darkerjoe [ TheNightGaveMeBlackEyes,ButIUseThemToSearchForLight ]
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Author: darkerjoe <xujoehall@gmail.com> | <gzxuchao@163.com>
// +----------------------------------------------------------------------
// | Description: MVC internal defaults and registration guard tests
// +----------------------------------------------------------------------
package mvc

import (
	"context"
	"testing"
)

func TestCSRFDefaultsAndRequestContext(t *testing.T) {
	var nilProtection *CSRFProtection
	if nilProtection.key() != "mvc.csrf" || nilProtection.header() != "X-CSRF-Token" || nilProtection.field() != "_csrf" {
		t.Fatal("nil CSRF protection defaults mismatch")
	}
	protection := &CSRFProtection{SessionKey: "session-key", HeaderName: "X-Custom", FormField: "custom_field"}
	if protection.key() != "session-key" || protection.header() != "X-Custom" || protection.field() != "custom_field" {
		t.Fatal("custom CSRF protection values mismatch")
	}
	ctx := context.WithValue(context.Background(), struct{}{}, "value")
	request := requestWithContext{ctx: ctx}
	if request.Ctx() != ctx {
		t.Fatal("requestWithContext did not return the wrapped context")
	}
}

func assertMVCpanics(t *testing.T, fn func()) {
	t.Helper()
	defer func() {
		if recover() == nil {
			t.Fatal("expected panic")
		}
	}()
	fn()
}

func TestDispatcherRegistrationPanics(t *testing.T) {
	d := New(Options{})
	assertMVCpanics(t, func() { d.Controller("", struct{}{}) })
	assertMVCpanics(t, func() { d.Controller("nil", nil) })
	assertMVCpanics(t, func() { d.Controller("nilptr", (*struct{})(nil)) })
	assertMVCpanics(t, func() { d.Controller("scalar", 42) })
	assertMVCpanics(t, func() { d.ControllerFactory("", nil) })
	assertMVCpanics(t, func() { d.ControllerFactory("factory", nil) })
	d.Controller("dup", struct{}{})
	assertMVCpanics(t, func() { d.Controller("dup", struct{}{}) })
	assertMVCpanics(t, func() { d.Action("missing", "run", ActionSpec{}) })
	assertMVCpanics(t, func() { d.Action("", "run", ActionSpec{}) })
}
