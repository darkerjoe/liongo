// +----------------------------------------------------------------------
// | darkerjoe [ TheNightGaveMeBlackEyes,ButIUseThemToSearchForLight ]
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Author: darkerjoe <xujoehall@gmail.com> | <gzxuchao@163.com>
// +----------------------------------------------------------------------
// | Description: Durable event envelope tests
// +----------------------------------------------------------------------
package event

import (
	"encoding/json"
	"testing"
	"time"
)

func TestEnvelopeValidate(t *testing.T) {
	id, err := NewEventID()
	if err != nil {
		t.Fatal(err)
	}
	if id == "" {
		t.Fatal("NewEventID returned empty id")
	}
	valid := Envelope{
		ID: id, Type: "task.created", SchemaVersion: 1,
		RootID: "root-1", RootType: "task", RootVersion: 1,
		OccurredAt: time.Now().UTC(), Payload: json.RawMessage(`{"id":"1"}`),
	}
	if err := valid.Validate(); err != nil {
		t.Fatalf("valid envelope: %v", err)
	}
	cases := map[string]func(*Envelope){
		"id":            func(e *Envelope) { e.ID = "" },
		"type":          func(e *Envelope) { e.Type = "" },
		"schema":        func(e *Envelope) { e.SchemaVersion = 0 },
		"root":          func(e *Envelope) { e.RootID = "" },
		"root type":     func(e *Envelope) { e.RootType = "" },
		"root version":  func(e *Envelope) { e.RootVersion = -1 },
		"occurred at":   func(e *Envelope) { e.OccurredAt = time.Time{} },
		"invalid json":  func(e *Envelope) { e.Payload = json.RawMessage(`{`) },
		"empty payload": func(e *Envelope) { e.Payload = nil },
	}
	for name, mutate := range cases {
		candidate := valid
		mutate(&candidate)
		if err := candidate.Validate(); err == nil {
			t.Errorf("%s: expected validation error", name)
		}
	}
}
