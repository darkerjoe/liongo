// +----------------------------------------------------------------------
// | darkerjoe [ TheNightGaveMeBlackEyes,ButIUseThemToSearchForLight ]
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Author: darkerjoe <xujoehall@gmail.com> | <gzxuchao@163.com>
// +----------------------------------------------------------------------
// | Description: In-memory event stream for tests and local development
// +----------------------------------------------------------------------
package eventstore

import (
	"context"
	"fmt"
	"sync"

	"github.com/darkerjoe/liongo/core"
	"github.com/darkerjoe/liongo/ddd/domain/event"
)

// Memory is a concurrency-safe in-memory Store. It is intended for tests and
// local development only; transaction rollback cannot undo its appends.
type Memory struct {
	mu           sync.RWMutex
	records      []event.Record
	versions     map[string]int64
	eventIDs     map[string]struct{}
	nextPosition int64
}

var (
	_ Store         = (*Memory)(nil)
	_ PositionStore = (*Memory)(nil)
)

// LatestPosition returns the latest assigned global position.
func (m *Memory) LatestPosition(ctx context.Context) (int64, error) {
	ctx = normalizeContext(ctx)
	if err := ctx.Err(); err != nil {
		return 0, err
	}
	m.mu.RLock()
	defer m.mu.RUnlock()
	return m.nextPosition, nil
}

// NewMemory creates an empty in-memory event stream.
func NewMemory() *Memory {
	return &Memory{
		versions: make(map[string]int64),
		eventIDs: make(map[string]struct{}),
	}
}

// CurrentVersion returns the latest stream version, or zero for a new stream.
func (m *Memory) CurrentVersion(ctx context.Context, stream string) (int64, error) {
	ctx = normalizeContext(ctx)
	if err := ctx.Err(); err != nil {
		return 0, err
	}
	if !streamPattern.MatchString(stream) {
		return 0, fmt.Errorf("%w: %q", ErrInvalidStream, stream)
	}
	m.mu.RLock()
	defer m.mu.RUnlock()
	return m.versions[stream], nil
}

// Append appends events to a stream. The transaction argument is ignored by
// the memory implementation; database-backed stores use it.
func (m *Memory) Append(ctx context.Context, _ core.Db, stream string, expectedVersion int64, events []event.Envelope) ([]event.Record, error) {
	ctx = normalizeContext(ctx)
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if err := validateAppend(stream, expectedVersion, events); err != nil {
		return nil, err
	}

	m.mu.Lock()
	defer m.mu.Unlock()

	current := m.versions[stream]
	if current != expectedVersion {
		return nil, fmt.Errorf("%w: stream %q expected %d, current %d", ErrVersionConflict, stream, expectedVersion, current)
	}
	for i := range events {
		if _, exists := m.eventIDs[events[i].ID]; exists {
			return nil, fmt.Errorf("%w: %s", ErrDuplicateEvent, events[i].ID)
		}
	}

	records := make([]event.Record, 0, len(events))
	for i := range events {
		m.nextPosition++
		record := event.Record{
			Position:      m.nextPosition,
			Stream:        stream,
			StreamVersion: current + int64(i+1),
			Envelope:      cloneEnvelope(events[i]),
		}
		records = append(records, record)
	}
	for i := range records {
		m.records = append(m.records, cloneRecord(records[i]))
		m.eventIDs[records[i].ID] = struct{}{}
	}
	m.versions[stream] = current + int64(len(records))
	return records, nil
}

// Read returns records strictly after fromPosition, ordered by global position.
func (m *Memory) Read(ctx context.Context, fromPosition int64, limit int) ([]event.Record, error) {
	ctx = normalizeContext(ctx)
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if err := validateRead(fromPosition, limit); err != nil {
		return nil, err
	}

	m.mu.RLock()
	defer m.mu.RUnlock()

	out := make([]event.Record, 0, min(limit, len(m.records)))
	for i := range m.records {
		if m.records[i].Position <= fromPosition {
			continue
		}
		out = append(out, cloneRecord(m.records[i]))
		if len(out) == limit {
			break
		}
	}
	return out, nil
}

// ReadStream returns records strictly after fromVersion, ordered by stream
// version.
func (m *Memory) ReadStream(ctx context.Context, stream string, fromVersion int64, limit int) ([]event.Record, error) {
	ctx = normalizeContext(ctx)
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if !streamPattern.MatchString(stream) {
		return nil, fmt.Errorf("%w: %q", ErrInvalidStream, stream)
	}
	if err := validateRead(fromVersion, limit); err != nil {
		return nil, err
	}

	m.mu.RLock()
	defer m.mu.RUnlock()

	out := make([]event.Record, 0, min(limit, len(m.records)))
	for i := range m.records {
		if m.records[i].Stream != stream || m.records[i].StreamVersion <= fromVersion {
			continue
		}
		out = append(out, cloneRecord(m.records[i]))
		if len(out) == limit {
			break
		}
	}
	return out, nil
}
