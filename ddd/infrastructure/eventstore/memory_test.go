// +----------------------------------------------------------------------
// | darkerjoe [ TheNightGaveMeBlackEyes,ButIUseThemToSearchForLight ]
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Author: darkerjoe <xujoehall@gmail.com> | <gzxuchao@163.com>
// +----------------------------------------------------------------------
// | Description: In-memory event stream tests
// +----------------------------------------------------------------------
package eventstore

import (
	"context"
	"encoding/json"
	"errors"
	"testing"
	"time"

	"github.com/darkerjoe/liongo/ddd/domain/event"
)

func envelope(id string, rootVersion int64) event.Envelope {
	return event.Envelope{
		ID: id, Type: "task.created", SchemaVersion: 1,
		RootID: "task-1", RootType: "task", RootVersion: rootVersion,
		OccurredAt: time.Now().UTC(), Payload: json.RawMessage(`{"id":"task-1"}`),
		Metadata: map[string]string{"trace_id": "trace-1"},
	}
}

func TestMemoryAppendAndRead(t *testing.T) {
	ctx := context.Background()
	store := NewMemory()
	records, err := store.Append(ctx, nil, "root:task:task-1", 0, []event.Envelope{
		envelope("e1", 1), envelope("e2", 1),
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(records) != 2 || records[0].Position != 1 || records[1].Position != 2 {
		t.Fatalf("records=%+v", records)
	}
	if version, err := store.CurrentVersion(ctx, "root:task:task-1"); err != nil || version != 2 {
		t.Fatalf("version=%d err=%v", version, err)
	}
	all, err := store.Read(ctx, 0, 10)
	if err != nil || len(all) != 2 {
		t.Fatalf("all=%+v err=%v", all, err)
	}
	page, err := store.Read(ctx, all[0].Position, 10)
	if err != nil || len(page) != 1 || page[0].ID != "e2" {
		t.Fatalf("page=%+v err=%v", page, err)
	}
	stream, err := store.ReadStream(ctx, "root:task:task-1", 1, 10)
	if err != nil || len(stream) != 1 || stream[0].StreamVersion != 2 {
		t.Fatalf("stream=%+v err=%v", stream, err)
	}
}

func TestMemoryVersionConflictAndDuplicate(t *testing.T) {
	ctx := context.Background()
	store := NewMemory()
	if _, err := store.Append(ctx, nil, "root:task:task-1", 0, []event.Envelope{envelope("e1", 1)}); err != nil {
		t.Fatal(err)
	}
	if _, err := store.Append(ctx, nil, "root:task:task-1", 0, []event.Envelope{envelope("e2", 1)}); !errors.Is(err, ErrVersionConflict) {
		t.Fatalf("version error=%v", err)
	}
	if _, err := store.Append(ctx, nil, "root:task:task-1", 1, []event.Envelope{envelope("e1", 1)}); !errors.Is(err, ErrDuplicateEvent) {
		t.Fatalf("duplicate error=%v", err)
	}
	if got, _ := store.ReadStream(ctx, "root:task:task-1", 0, 10); len(got) != 1 {
		t.Fatalf("stream length=%d, want 1", len(got))
	}
}

func TestMemoryValidationIsAtomic(t *testing.T) {
	ctx := context.Background()
	store := NewMemory()
	_, err := store.Append(ctx, nil, "root:task:task-1", 0, []event.Envelope{
		envelope("e1", 1), envelope("e1", 1),
	})
	if !errors.Is(err, ErrDuplicateEvent) {
		t.Fatalf("duplicate batch error=%v", err)
	}
	if got, _ := store.Read(ctx, 0, 10); len(got) != 0 {
		t.Fatalf("invalid batch persisted %d records", len(got))
	}
}
