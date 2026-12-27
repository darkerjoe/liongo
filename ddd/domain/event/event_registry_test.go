// +----------------------------------------------------------------------
// | darkerjoe [ TheNightGaveMeBlackEyes,ButIUseThemToSearchForLight ]
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Author: darkerjoe <xujoehall@gmail.com> | <gzxuchao@163.com>
// +----------------------------------------------------------------------
// | Description: Event registry, envelope conversion and stream tests
// +----------------------------------------------------------------------
package event

import (
	"encoding/json"
	"fmt"
	"testing"
	"time"
)

type registryEvent struct {
	Value string
}

func (registryEvent) GetName() string          { return "task.created" }
func (registryEvent) GetDesc() string          { return "task created" }
func (e registryEvent) GetAttr() any           { return e }
func (registryEvent) GetOccurredOn() time.Time { return time.Now().UTC() }

type unencodableEvent struct {
	Channel chan int
}

func (unencodableEvent) GetName() string          { return "task.broken" }
func (unencodableEvent) GetDesc() string          { return "broken" }
func (e unencodableEvent) GetAttr() any           { return e }
func (unencodableEvent) GetOccurredOn() time.Time { return time.Now().UTC() }

func TestEventRegistry(t *testing.T) {
	name := fmt.Sprintf("registry-event-%d", time.Now().UnixNano())
	RegisterEvent(name, func() (Event, error) { return registryEvent{Value: "x"}, nil })
	created, err := NewEvent(name)
	if err != nil || created == nil {
		t.Fatalf("NewEvent=(%v,%v)", created, err)
	}
	if _, err := NewEvent("event-missing-" + name); err == nil {
		t.Fatal("missing event should fail")
	}
}

func TestEnvelopeFromEventAndStreamName(t *testing.T) {
	envelope, err := EnvelopeFromEvent(registryEvent{Value: "x"}, "root-1", "task", 3)
	if err != nil {
		t.Fatal(err)
	}
	if envelope.RootID != "root-1" || envelope.RootType != "task" || envelope.RootVersion != 3 || envelope.Type != "task.created" || !json.Valid(envelope.Payload) {
		t.Fatalf("envelope=%+v", envelope)
	}
	if got := StreamName("task", "root-1"); got != "root:task:root-1" {
		t.Fatalf("stream name=%q", got)
	}
	if _, err := EnvelopeFromEvent(nil, "root-1", "task", 1); err == nil {
		t.Fatal("nil domain event should fail")
	}
	if _, err := EnvelopeFromEvent(unencodableEvent{}, "root-1", "task", 1); err == nil {
		t.Fatal("unencodable payload should fail")
	}
}

func TestStreamBaseHelpers(t *testing.T) {
	stream := StreamStatic("orders", "1")
	if stream.GetName() != "orders" || stream.GetVersion() != "1" {
		t.Fatalf("stream=%+v", stream)
	}
	if stream.SetName("orders-v2") != Stream(stream) || stream.SetVersion("2") != Stream(stream) {
		t.Fatal("setters should return the same stream")
	}
	reloaded := stream.ReLoader("3")
	if reloaded.GetName() != "orders-v2" || reloaded.GetVersion() != "3" || reloaded == Stream(stream) {
		t.Fatalf("reloaded=%+v", reloaded)
	}
}
