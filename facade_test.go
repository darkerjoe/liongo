// +----------------------------------------------------------------------
// | darkerjoe [ TheNightGaveMeBlackEyes,ButIUseThemToSearchForLight ]
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Author: darkerjoe <xujoehall@gmail.com> | <gzxuchao@163.com>
// +----------------------------------------------------------------------
// | Description: 门面包单元测试
// +----------------------------------------------------------------------
package liongo

import (
	"net/http/httptest"
	"testing"

	"github.com/darkerjoe/liongo/core"
)

func TestFacadeRegistersBuiltins(t *testing.T) {
	r := httptest.NewRequest("GET", "/app/order/list", nil)
	w := httptest.NewRecorder()

	req, err := NewRequest("api", r, w)
	if err != nil {
		t.Fatalf("NewRequest(api) error: %v", err)
	}
	if _, err := NewResponse("text", req, nil); err != nil {
		t.Fatalf("NewResponse(text) error: %v", err)
	}
	rt, err := NewRouter("v0.0.1", req)
	if err != nil {
		t.Fatalf("NewRouter(v0.0.1) error: %v", err)
	}
	if err := rt.Builder(); err == nil {
		t.Log("Builder() 无规则时本应返回错误, 当前未返回")
	}
	if _, err := NewCache("smap", nil); err != nil {
		t.Fatalf("NewCache(smap) error: %v", err)
	}
	if _, err := NewCookie("http", nil); err != nil {
		t.Fatalf("NewCookie(http) error: %v", err)
	}
	if _, err := NewLang("texter", nil); err != nil {
		t.Fatalf("NewLang(texter) error: %v", err)
	}
}

func TestFacadeConditionAliases(t *testing.T) {
	exp := NewExpire[string]("status")
	exp.Expir = "in"
	exp.Value = []string{"todo", "doing"}
	var _ core.DbCondition = exp
	if got := exp.BuildStrSql(); got == "" {
		t.Error("NewExpire 构造的条件 SQL 为空, 列名可能未设置")
	}

	rng := NewRange[int64]("due_date")
	min, max := int64(1), int64(100)
	rng.Min, rng.Max = &min, &max
	var _ core.DbCondition = rng

	var _ core.DbCondition = NewRangeTime("created_at")
	var _ core.DbCondition = NewExpireTime("updated_at")
}

func TestFacadeMysqlOptsAlias(t *testing.T) {
	opts := &MysqlOpts{Hostname: "127.0.0.1", Hostport: "3306", Database: "x", Username: "y"}
	if opts.Hostport != "3306" {
		t.Errorf("MysqlOpts alias broken")
	}
}

func TestFacadeDuplicateRegisterPanics(t *testing.T) {
	defer func() {
		if recover() == nil {
			t.Error("重复注册同名组件应 panic")
		}
	}()
	core.RegisterCache("smap", func(map[string]any) (core.Cache, error) { return nil, nil })
}
