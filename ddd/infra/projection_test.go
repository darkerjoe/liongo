// +----------------------------------------------------------------------
// | darkerjoe [ TheNightGaveMeBlackEyes,ButIUseThemToSearchForLight ]
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Author: darkerjoe <xujoehall@gmail.com> | <gzxuchao@163.com>
// +----------------------------------------------------------------------
// | Description: 投影器测试
// +----------------------------------------------------------------------

package infra

import (
	"testing"
	"time"

	"github.com/darkerjoe/liongo/v8/ddd/event"
	"github.com/darkerjoe/liongo/v8/ddd/model"
)

type testEvent struct{}

func (e testEvent) GetName() string          { return "Foo" }
func (e testEvent) GetDesc() string          { return "foo" }
func (e testEvent) GetAttr() any             { return nil }
func (e testEvent) GetOccurredOn() time.Time { return time.Now() }

type testEntity struct {
	model.EntityBase
}

// 合法投影
type okProjection struct {
	ProjectionParent
	hits int
}

func (p *okProjection) ProjectFoo(e event.Event) error {
	p.hits++
	return nil
}

// 非法签名(无参数)
type badProjection struct {
	ProjectionParent
}

func (p *badProjection) ProjectFoo() {}

func newEntity() *testEntity {
	entity := &testEntity{}
	entity.Initialize(map[string]any{"id": "1"}, nil)
	entity.Events = append(entity.Events, testEvent{})
	return entity
}

func TestProjectionOK(t *testing.T) {
	proj := &okProjection{}
	result := proj.Project(proj, newEntity())
	if err, exist := result["Foo"]; !exist || err != nil {
		t.Fatalf("result = %v, want Foo:nil", result)
	}
	if proj.hits != 1 {
		t.Errorf("hits = %d, want 1", proj.hits)
	}
}

func TestProjectionInvalidSignature(t *testing.T) {
	proj := &badProjection{}
	result := proj.Project(proj, newEntity())
	if err, exist := result["Foo"]; !exist || err == nil {
		t.Fatalf("非法签名应记录错误, result = %v", result)
	}
}

func TestProjectionNil(t *testing.T) {
	proj := &okProjection{}
	result := proj.Project(nil, newEntity())
	if result["error"] == nil {
		t.Fatal("nil 投影应返回错误")
	}
}
