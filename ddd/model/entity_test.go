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

	"github.com/darkerjoe/liongo/v8/ddd/event"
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
}

type fakeSubscriber struct {
	count *int
}

func (s fakeSubscriber) GetName() string { return "fake" }
func (s fakeSubscriber) GetDesc() string { return "fake" }
func (s fakeSubscriber) Handler(e event.Event) error {
	*s.count++
	return nil
}

func TestRecordSameEventTwice(t *testing.T) {
	entity := &fakeEntity{}
	entity.Initialize(map[string]any{"id": "1"}, nil)

	if err := entity.RecordAndPublisherEvent(entity, fakeEvent{name: "Placed"}, false); err != nil {
		t.Fatal(err)
	}
	if err := entity.RecordAndPublisherEvent(entity, fakeEvent{name: "Placed"}, false); err != nil {
		t.Fatal(err)
	}

	if got := len(entity.GetEvents()); got != 2 {
		t.Fatalf("同名事件应记录 2 次, got %d", got)
	}
	entity.ClearEvents()
	if got := len(entity.GetEvents()); got != 0 {
		t.Fatalf("ClearEvents 后应为 0, got %d", got)
	}
}

func TestPublishOrderAndTwice(t *testing.T) {
	count := 0
	pub := &PublisherBase{
		Routes: []PublisherRoute{{
			Event:      fakeEvent{name: "Placed"},
			Subscriber: []Subscriber{fakeSubscriber{count: &count}},
		}},
	}

	entity := &fakeEntity{}
	entity.Initialize(map[string]any{"id": "1"}, pub)
	for i := 0; i < 2; i++ {
		if err := entity.RecordAndPublisherEvent(entity, fakeEvent{name: "Placed"}, true); err != nil {
			t.Fatalf("publish error: %v", err)
		}
	}
	// 每次记录只发布本次事件, 发布成功后清理, 因此两次记录订阅者共收到 2 次
	if count != 2 {
		t.Fatalf("subscriber count = %d, want 2", count)
	}
	if len(entity.GetEvents()) != 0 {
		t.Fatalf("发布成功后应清理事件, got %d", len(entity.GetEvents()))
	}
}

func TestPublishWithoutRoute(t *testing.T) {
	pub := &PublisherBase{}
	entity := &fakeEntity{}
	entity.Initialize(map[string]any{"id": "1"}, pub)
	err := entity.RecordAndPublisherEvent(entity, fakeEvent{name: "Placed"}, true)
	if err == nil {
		t.Fatal("无路由时应返回错误")
	}
}
