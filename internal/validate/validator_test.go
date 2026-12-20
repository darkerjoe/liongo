// +----------------------------------------------------------------------
// | darkerjoe [ TheNightGaveMeBlackEyes,ButIUseThemToSearchForLight ]
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Author: darkerjoe <xujoehall@gmail.com> | <gzxuchao@163.com>
// +----------------------------------------------------------------------
// | Description: tag 验证器测试
// +----------------------------------------------------------------------

package validate

import (
	"strings"
	"testing"

	"github.com/darkerjoe/liongo/v8/core"
	"github.com/darkerjoe/liongo/v8/internal/lang"
)

type userForm struct {
	Name  string   `json:"name" validate:"required,min=2,max=16"`
	Age   int      `json:"age" validate:"required,min=18,max=99"`
	Email string   `json:"email" validate:"required,email"`
	Site  string   `json:"site" validate:"url"`
	Tags  []string `json:"tags" validate:"required,min=1"`
	Level string   `json:"level" validate:"in=low|mid|high"`
}

func TestValidateStructOK(t *testing.T) {
	v, _ := New(nil)
	form := &userForm{
		Name: "joe", Age: 30, Email: "a@b.com",
		Site: "https://example.com", Tags: []string{"x"}, Level: "mid",
	}
	if errs := v.Struct(form); len(errs) != 0 {
		t.Fatalf("期望通过, got %v", errs)
	}
}

func TestValidateStructErrors(t *testing.T) {
	v, _ := New(nil)
	form := &userForm{Name: "j", Age: 10, Email: "bad", Site: "x", Level: "h"}
	errs := v.Struct(form)

	for _, field := range []string{"name", "age", "email", "site", "level", "tags"} {
		if len(errs[field]) == 0 {
			t.Errorf("字段 %s 应有错误, got %v", field, errs)
		}
	}
}

func TestValidateVar(t *testing.T) {
	v, _ := New(nil)
	if errs := v.Var("a@b.com", "required,email"); len(errs) != 0 {
		t.Errorf("期望通过, got %v", errs)
	}
	if errs := v.Var("", "required"); len(errs["value"]) == 0 {
		t.Error("required 应报错")
	}
	if errs := v.Var(5, "between=1|10,numeric"); len(errs) != 0 {
		t.Errorf("between 期望通过, got %v", errs)
	}
}

func TestValidateCustomRule(t *testing.T) {
	v, _ := New(nil)
	v.RegisterRule("even", func(value any, param string) bool {
		number, ok := value.(int)
		return ok && number%2 == 0
	})
	if errs := v.Var(3, "even"); len(errs) == 0 {
		t.Error("自定义规则应失败")
	}
	if errs := v.Var(4, "even"); len(errs) != 0 {
		t.Error("自定义规则应通过")
	}
}

func TestValidateCustomMessage(t *testing.T) {
	v, _ := New(nil)
	v.SetMessages(map[string]string{"validate.required": "必填"})
	errs := v.Var("", "required")
	if errs["value"][0] != "必填" {
		t.Errorf("message = %v", errs["value"])
	}
}

func TestValidateLocale(t *testing.T) {
	texter, err := lang.NewTexter(nil)
	if err != nil {
		t.Fatal(err)
	}
	v, err := New(map[string]any{"lang": texter})
	if err != nil {
		t.Fatal(err)
	}

	form := &userForm{Name: "j"}
	enErrs := v.Struct(form)
	if len(enErrs["name"]) == 0 || !strings.Contains(enErrs["name"][0], "at least") {
		t.Fatalf("en errors = %v", enErrs)
	}

	localeValidate, ok := v.(core.LocaleValidate)
	if !ok {
		t.Fatal("validator should implement core.LocaleValidate")
	}
	zhErrs := localeValidate.StructFor("zh-CN", form)
	if len(zhErrs["name"]) == 0 || !strings.Contains(zhErrs["name"][0], "不能小于") {
		t.Fatalf("zh errors = %v", zhErrs)
	}
}

var _ core.Validate = (*Validator)(nil)
var _ core.LocaleValidate = (*Validator)(nil)
