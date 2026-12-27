// +----------------------------------------------------------------------
// | darkerjoe [ TheNightGaveMeBlackEyes,ButIUseThemToSearchForLight ]
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Author: darkerjoe <xujoehall@gmail.com> | <gzxuchao@163.com>
// +----------------------------------------------------------------------
// | Description: Entity accessors, identifiers and event validation tests
// +----------------------------------------------------------------------
package model

import (
	"testing"
	"time"

	"github.com/darkerjoe/liongo/ddd/domain/event"
)

type modelEvent struct{}

func (modelEvent) GetName() string          { return "Happened" }
func (modelEvent) GetDesc() string          { return "happened" }
func (modelEvent) GetAttr() any             { return nil }
func (modelEvent) GetOccurredOn() time.Time { return time.Now() }

func TestEntityBaseAccessors(t *testing.T) {
	entity := &fakeEntity{}
	entity.Initialize(map[string]any{"id": 1})
	if entity.GetEntityAttr()["id"] != 1 {
		t.Fatalf("attrs=%v", entity.GetEntityAttr())
	}
	if len(entity.GetEvents()) != 0 || entity.GetVersion() != 0 {
		t.Fatalf("fresh entity events=%d version=%d", len(entity.GetEvents()), entity.GetVersion())
	}
	entity.SetVersion(4)
	if entity.GetVersion() != 4 {
		t.Fatalf("version=%d", entity.GetVersion())
	}

	id, ok := entity.NewEntityId()
	if !ok || id.GetId() == "" {
		t.Fatalf("new entity id ok=%v id=%v", ok, id)
	}
	if entity.GetEntityId() != id || entity.GetEntityIdString() != id.GetId() {
		t.Fatalf("bound id mismatch: %v %q", entity.GetEntityId(), entity.GetEntityIdString())
	}

	same, ok := entity.InsEntityId(id.GetId())
	if !ok || !same.Equal(id) || same.GetId() != id.GetId() {
		t.Fatalf("InsEntityId ok=%v id=%v", ok, same)
	}
	other, ok := entity.InsEntityId("")
	if !ok || other.GetId() == "" {
		t.Fatalf("empty InsEntityId should generate ok=%v id=%v", ok, other)
	}
	if other.Equal(id) {
		t.Fatal("generated id should differ")
	}
	if entity.GetEntityId() != other {
		t.Fatal("InsEntityId should rebind the entity id")
	}
	if _, ok := entity.InsEntityId("not-a-valid-id"); ok {
		t.Fatal("invalid id should be rejected")
	}
}

func TestEntityIdStaticAndEqual(t *testing.T) {
	first, ok := EntityIdStatic("")
	if !ok || first.GetId() == "" {
		t.Fatalf("generated id ok=%v id=%v", ok, first)
	}
	copied, ok := EntityIdStatic(first.GetId())
	if !ok || !copied.Equal(first) {
		t.Fatalf("copied id ok=%v", ok)
	}
	second, _ := EntityIdStatic("")
	if first.Equal(second) {
		t.Fatal("two generated ids must differ")
	}
	if _, ok := EntityIdStatic("invalid"); ok {
		t.Fatal("invalid id must be rejected")
	}
}

func TestRecordEventValidation(t *testing.T) {
	entity := &fakeEntity{}
	entity.Initialize(map[string]any{"id": 1})
	var nilEntity *fakeEntity
	if err := entity.RecordEvent(nil, modelEvent{}); err == nil {
		t.Fatal("nil self should fail")
	}
	if err := entity.RecordEvent(entity, nil); err == nil {
		t.Fatal("nil event should fail")
	}
	if err := entity.RecordEvent(nilEntity, modelEvent{}); err == nil {
		t.Fatal("typed nil pointer should fail")
	}
	applyEntity := &wrongApplyEntity{}
	applyEntity.Initialize(map[string]any{"id": 1})
	if err := applyEntity.RecordEvent(applyEntity, event.Event(modelEvent{})); err == nil {
		t.Fatal("apply method with wrong argument should fail")
	}
}

type wrongApplyEntity struct {
	EntityBase
}

func (*wrongApplyEntity) ApplyHappened(string) {}
