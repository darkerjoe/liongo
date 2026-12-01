// +----------------------------------------------------------------------
// | darkerjoe [ TheNightGaveMeBlackEyes,ButIUseThemToSearchForLight ]
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Author: darkerjoe <gzxuchao@163.com>
// +----------------------------------------------------------------------
// | Description: 服务基类测试
// +----------------------------------------------------------------------
package service

import (
	"errors"
	"testing"

	"github.com/darkerjoe/liongo/ddd/model"
)

type testEntity struct {
	model.EntityBase
}

func TestServiceHandle(t *testing.T) {
	sb := &ServiceBase{}
	sb.Initialize()

	entity := &testEntity{}
	entity.Initialize(map[string]any{"id": "1", "title": "demo"}, nil)

	got, err := sb.Handle(map[string]any{"title": "demo"}, func(params map[string]any) (model.Entity, error) {
		return entity, nil
	})
	if err != nil {
		t.Fatalf("Handle error: %v", err)
	}
	if got == nil {
		t.Fatal("Handle 应返回实体")
	}

	body := sb.Render()
	data, ok := body["data"].(map[string]any)
	if !ok || data["title"] != "demo" {
		t.Errorf("Render data = %v", body["data"])
	}
}

func TestServiceHandleError(t *testing.T) {
	sb := &ServiceBase{}
	sb.Initialize()

	_, err := sb.Handle(nil, func(params map[string]any) (model.Entity, error) {
		return nil, errors.New("boom")
	})
	if err == nil {
		t.Fatal("应返回错误")
	}
	body := sb.Render()
	if body["code"] != 500 {
		t.Errorf("code = %v, want 500", body["code"])
	}
}
