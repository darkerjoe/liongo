// +----------------------------------------------------------------------
// | darkerjoe [ TheNightGaveMeBlackEyes,ButIUseThemToSearchForLight ]
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Author: darkerjoe <xujoehall@gmail.com> | <gzxuchao@163.com>
// +----------------------------------------------------------------------
// | Description: validator edge coverage
// +----------------------------------------------------------------------
package validate

import "testing"

func TestValidateMoreRules(t *testing.T) {
	v, err := New(nil)
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	cases := []struct {
		value any
		rules string
		ok    bool
	}{
		{"abc", "len=3", true},
		{"abc", "len=2", false},
		{"abc", "len=bad", false},
		{"abc", "max=2", false},
		{"abc", "max=bad", false},
		{"abc", "min=bad", false},
		{"x", "between=1|3", true},
		{"x", "between=1", false},
		{"x", "between=1|bad", false},
		{"bad", "email", false},
		{"https://example.com", "url", true},
		{"not-a-url", "url", false},
		{"mid", "in=low|mid|high", true},
		{"other", "in=low|mid|high", false},
		{"12.5", "numeric", true},
		{"12.5x", "numeric", false},
		{"2026-12-28", "date", true},
		{"2026-12-28 10:00:00", "date", true},
		{"2026-12-28T10:00:00Z", "date", true},
		{"not-date", "date", false},
		{"true", "bool", true},
		{true, "bool", true},
		{"not-bool", "bool", false},
		{"abc123", "regex=^[a-z]+[0-9]+$", true},
		{"abc", "regex=^[a-z]+[0-9]+$", false},
		{"abc", "regex=[", false},
	}
	for _, tc := range cases {
		errs := v.Var(tc.value, tc.rules)
		if (len(errs) == 0) != tc.ok {
			t.Fatalf("value=%v rules=%q errs=%v, want ok=%v", tc.value, tc.rules, errs, tc.ok)
		}
	}
	if errs := v.Var("", "required,min=2"); len(errs["value"]) != 1 {
		t.Fatalf("required/min errors = %v", errs)
	}
	if errs := v.Var(nil, "required"); len(errs["value"]) == 0 {
		t.Fatal("nil required should fail")
	}
}

type nestedForm struct {
	Child childForm
	Name  string
}

type childForm struct {
	Email string `validate:"required,email"`
}

func TestValidateNestedAndPointerRules(t *testing.T) {
	v, err := New(nil)
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	errs := v.Struct(&nestedForm{Name: "x", Child: childForm{Email: "bad"}})
	if len(errs) == 0 {
		t.Fatal("nested validation should fail")
	}
	if len(v.Var(&childForm{Email: "a@b.com"}, "required")) != 0 {
		t.Fatal("non-nil pointer should satisfy required")
	}
	if len(v.Var([]string{}, "required")) == 0 {
		t.Fatal("empty slice should fail required")
	}
}
