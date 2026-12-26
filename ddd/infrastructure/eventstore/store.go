// +----------------------------------------------------------------------
// | darkerjoe [ TheNightGaveMeBlackEyes,ButIUseThemToSearchForLight ]
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Author: darkerjoe <xujoehall@gmail.com> | <gzxuchao@163.com>
// +----------------------------------------------------------------------
// | Description: Durable event stream contract and errors
// +----------------------------------------------------------------------
package eventstore

import (
	"context"
	"errors"
	"fmt"
	"regexp"
	"strings"

	"github.com/darkerjoe/liongo/core"
	"github.com/darkerjoe/liongo/ddd/domain/event"
)

var (
	// ErrVersionConflict means the stream's current version differs from the
	// version supplied by the caller.
	ErrVersionConflict = errors.New("eventstore: version conflict")
	// ErrDuplicateEvent means an event id was already persisted.
	ErrDuplicateEvent = errors.New("eventstore: duplicate event")
	// ErrInvalidStream means the stream name is empty or invalid.
	ErrInvalidStream = errors.New("eventstore: invalid stream")
	// ErrInvalidBatch means the batch has no valid events.
	ErrInvalidBatch = errors.New("eventstore: invalid event batch")
	// ErrInvalidLimit means a read limit is not positive.
	ErrInvalidLimit = errors.New("eventstore: invalid limit")
	// ErrInvalidCursor means a read cursor is negative.
	ErrInvalidCursor = errors.New("eventstore: invalid cursor")
	// ErrUnsupportedStore means the supplied DB object cannot execute raw SQL.
	ErrUnsupportedStore = errors.New("eventstore: db driver does not support transaction-aware SQL")
)

var streamPattern = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9_.:/-]{0,254}$`)

// Store is the durable event stream/outbox contract.
//
// Append(..., tx, ...) must be used with the transaction that also persists the
// aggregate. Passing nil causes implementations that support transactions to
// open their own transaction. expectedVersion is the stream version the caller
// observed before appending; 0 means the stream must be empty.
type Store interface {
	CurrentVersion(ctx context.Context, stream string) (int64, error)
	Append(ctx context.Context, tx core.Db, stream string, expectedVersion int64, events []event.Envelope) ([]event.Record, error)
	Read(ctx context.Context, fromPosition int64, limit int) ([]event.Record, error)
	ReadStream(ctx context.Context, stream string, fromVersion int64, limit int) ([]event.Record, error)
}

func normalizeContext(ctx context.Context) context.Context {
	if ctx == nil {
		return context.Background()
	}
	return ctx
}

func validateAppend(stream string, expectedVersion int64, events []event.Envelope) error {
	if !streamPattern.MatchString(strings.TrimSpace(stream)) {
		return fmt.Errorf("%w: %q", ErrInvalidStream, stream)
	}
	if expectedVersion < 0 {
		return fmt.Errorf("%w: expected version %d", ErrVersionConflict, expectedVersion)
	}
	if len(events) == 0 {
		return ErrInvalidBatch
	}
	seen := make(map[string]struct{}, len(events))
	for i := range events {
		if err := events[i].Validate(); err != nil {
			return fmt.Errorf("eventstore: event %d: %w", i, err)
		}
		if _, exists := seen[events[i].ID]; exists {
			return fmt.Errorf("%w: %s", ErrDuplicateEvent, events[i].ID)
		}
		seen[events[i].ID] = struct{}{}
	}
	return nil
}

func validateRead(from int64, limit int) error {
	if from < 0 {
		return ErrInvalidCursor
	}
	if limit <= 0 {
		return ErrInvalidLimit
	}
	return nil
}
