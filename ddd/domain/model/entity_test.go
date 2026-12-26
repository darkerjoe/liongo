// +----------------------------------------------------------------------
// | darkerjoe [ TheNightGaveMeBlackEyes,ButIUseThemToSearchForLight ]
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Author: darkerjoe <xujoehall@gmail.com> | <gzxuchao@163.com>
// +----------------------------------------------------------------------
// | Description: 领域实体事件测试
// +----------------------------------------------------------------------

package model

import (
	"testing"
	"time"

	"github.com/darkerjoe/liongo/ddd/domain/event"
)

type fakeEvent struct {
	name string
}

func (e fakeEvent) GetName() string          { return e.name }
func (e fakeEvent) GetDesc() string          { return e.name }
func (e fakeEvent) GetAttr() any             { return nil }
func (e fakeEvent) GetOccurredOn() time.Time { return time.Now() }

type fakeEntity struct {
	EntityBase
	applied int
}

func (e *fakeEntity) ApplyPlaced(event.Event) {
	e.applied++
}

func TestRecordSameEventTwice(t *testing.T) {
	entity := &fakeEntity{}
	entity.Initialize(map[string]any{"id": "1"})

	if err := entity.RecordEvent(entity, fakeEvent{name: "Placed"}); err != nil {
		t.Fatal(err)
	}
	if err := entity.RecordEvent(entity, fakeEvent{name: "Placed"}); err != nil {
		t.Fatal(err)
	}

	if got := len(entity.GetEvents()); got != 2 {
		t.Fatalf("同名事件应记录 2 次, got %d", got)
	}
	if entity.applied != 2 {
		t.Fatalf("Apply 回调次数=%d, want 2", entity.applied)
	}
	entity.ClearEvents()
	if got := len(entity.GetEvents()); got != 0 {
		t.Fatalf("ClearEvents 后应为 0, got %d", got)
	}
}

func TestRecordEventInvalidApplySignature(t *testing.T) {
	entity := &invalidApplyEntity{}
	entity.Initialize(map[string]any{"id": "1"})
	if err := entity.RecordEvent(entity, fakeEvent{name: "Placed"}); err == nil {
		t.Fatal("invalid Apply signature should return an error")
	}
}

type invalidApplyEntity struct {
	EntityBase
}

func (*invalidApplyEntity) ApplyPlaced() {}
