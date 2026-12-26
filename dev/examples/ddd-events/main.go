// +----------------------------------------------------------------------
// | darkerjoe [ TheNightGaveMeBlackEyes,ButIUseThemToSearchForLight ]
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Author: darkerjoe <xujoehall@gmail.com> | <gzxuchao@163.com>
// +----------------------------------------------------------------------
// | Description: 程序入口：dev/examples/ddd-events
// +----------------------------------------------------------------------
package main

import (
	"context"
	"encoding/json"
	"fmt"
	"sync"
	"time"

	"github.com/darkerjoe/liongo/core"
	"github.com/darkerjoe/liongo/ddd/domain/event"
	"github.com/darkerjoe/liongo/ddd/infrastructure/eventstore"
	"github.com/darkerjoe/liongo/ddd/infrastructure/projection"
)

type counterProjection struct {
	mu     sync.Mutex
	values map[string]int
}

func (p *counterProjection) Name() string { return "counter-read-model" }

func (p *counterProjection) Apply(_ context.Context, _ core.Db, record event.Record) error {
	var payload struct {
		Delta int `json:"delta"`
	}
	if err := json.Unmarshal(record.Payload, &payload); err != nil {
		return err
	}
	p.mu.Lock()
	p.values[record.RootID] += payload.Delta
	p.mu.Unlock()
	return nil
}

func main() {
	ctx := context.Background()
	store := eventstore.NewMemory()
	rootID := "counter-1"
	events := make([]event.Envelope, 0, 2)
	for _, delta := range []int{2, 3} {
		id, err := event.NewEventID()
		if err != nil {
			panic(err)
		}
		payload, err := json.Marshal(map[string]int{"delta": delta})
		if err != nil {
			panic(err)
		}
		events = append(events, event.Envelope{
			ID: id, Type: "counter.changed", SchemaVersion: 1,
			RootID: rootID, RootType: "counter", RootVersion: 1,
			OccurredAt: time.Now().UTC(), Payload: payload,
		})
	}
	if _, err := store.Append(ctx, nil, event.StreamName("counter", rootID), 0, events); err != nil {
		panic(err)
	}

	projectionState := &counterProjection{values: make(map[string]int)}
	checkpoints := projection.NewMemoryCheckpoints()
	projector, err := projection.NewProjector(projection.Options{
		Store: store, Projection: projectionState, Checkpoints: checkpoints,
		BatchSize: 10, MaxAttempts: 1, Backoff: time.Millisecond,
	})
	if err != nil {
		panic(err)
	}
	processed, err := projector.RunOnce(ctx)
	if err != nil {
		panic(err)
	}
	checkpoint, err := checkpoints.Load(ctx, projectionState.Name())
	if err != nil {
		panic(err)
	}
	fmt.Printf("processed=%d counter=%d checkpoint=%d\n", processed, projectionState.values[rootID], checkpoint)
}
