// +----------------------------------------------------------------------
// | darkerjoe [ TheNightGaveMeBlackEyes,ButIUseThemToSearchForLight ]
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Author: darkerjoe <gzxuchao@163.com>
// +----------------------------------------------------------------------
// | Description: tag 验证器测试
// +----------------------------------------------------------------------
package validate

import (
	"testing"

	"github.com/darkerjoe/liongo/core"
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

var _ core.Validate = (*Validator)(nil)
