// +----------------------------------------------------------------------
// | darkerjoe [ TheNightGaveMeBlackEyes,ButIUseThemToSearchForLight ]
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Author: darkerjoe <xujoehall@gmail.com> | <gzxuchao@163.com>
// +----------------------------------------------------------------------
// | Description: Event schema upcast tests
// +----------------------------------------------------------------------
package event

import (
	"encoding/json"
	"testing"
	"time"
)

type payloadUpcaster struct{}

func (payloadUpcaster) Type() string     { return "task.changed" }
func (payloadUpcaster) FromVersion() int { return 1 }
func (payloadUpcaster) Upcast(envelope Envelope) (Envelope, error) {
	var value map[string]any
	if err := json.Unmarshal(envelope.Payload, &value); err != nil {
		return Envelope{}, err
	}
	value["migrated"] = true
	envelope.Payload, _ = json.Marshal(value)
	return envelope, nil
}

func TestUpcast(t *testing.T) {
	id, err := NewEventID()
	if err != nil {
		t.Fatal(err)
	}
	input := Envelope{
		ID: id, Type: "task.changed", SchemaVersion: 1,
		RootID: "task-1", RootType: "task", RootVersion: 1,
		OccurredAt: time.Now().UTC(), Payload: json.RawMessage(`{"value":"x"}`),
	}
	out, err := Upcast(input, []Upcaster{payloadUpcaster{}})
	if err != nil {
		t.Fatal(err)
	}
	if out.SchemaVersion != 2 || out.ID != input.ID {
		t.Fatalf("out=%+v", out)
	}
	var payload map[string]any
	if err := json.Unmarshal(out.Payload, &payload); err != nil {
		t.Fatal(err)
	}
	if payload["migrated"] != true {
		t.Fatalf("payload=%s", out.Payload)
	}
}
