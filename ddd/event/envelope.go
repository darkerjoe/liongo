// +----------------------------------------------------------------------
// | darkerjoe [ TheNightGaveMeBlackEyes,ButIUseThemToSearchForLight ]
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Author: darkerjoe <xujoehall@gmail.com> | <gzxuchao@163.com>
// +----------------------------------------------------------------------
// | Description: Durable event envelope and stream record types
// +----------------------------------------------------------------------
package event

import (
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/darkerjoe/liongo/internal/x/tools"
)

// Envelope is the durable representation of a domain event.
type Envelope struct {
	ID            string            `json:"id"`
	Type          string            `json:"type"`
	SchemaVersion int               `json:"schema_version"`
	RootID        string            `json:"root_id"`
	RootType      string            `json:"root_type"`
	RootVersion   int64             `json:"root_version"`
	OccurredAt    time.Time         `json:"occurred_at"`
	Payload       json.RawMessage   `json:"payload"`
	Metadata      map[string]string `json:"metadata,omitempty"`
	CorrelationID string            `json:"correlation_id,omitempty"`
	CausationID   string            `json:"causation_id,omitempty"`
}

// Record is one persisted entry in an event stream.
type Record struct {
	Position      int64  `json:"position"`
	Stream        string `json:"stream"`
	StreamVersion int64  `json:"stream_version"`
	Envelope
}

// NewEventID returns a globally unique UUID v7 event identifier using the
// framework UID helper.
func NewEventID() (string, error) {
	return tools.BuildUid(7)
}

// StreamName returns the canonical stream name for a root.
func StreamName(rootType, rootID string) string {
	return "root:" + rootType + ":" + rootID
}

// EnvelopeFromEvent converts a domain event to a durable event envelope.
func EnvelopeFromEvent(domain Event, rootID, rootType string, rootVersion int64) (Envelope, error) {
	if domain == nil {
		return Envelope{}, errors.New("event: domain event is nil")
	}
	id, err := NewEventID()
	if err != nil {
		return Envelope{}, fmt.Errorf("event: create id: %w", err)
	}
	payload, err := json.Marshal(domain)
	if err != nil {
		return Envelope{}, fmt.Errorf("event: encode payload: %w", err)
	}
	envelope := Envelope{
		ID: id, Type: domain.GetName(), SchemaVersion: 1,
		RootID: rootID, RootType: rootType, RootVersion: rootVersion,
		OccurredAt: domain.GetOccurredOn(), Payload: payload,
	}
	if err := envelope.Validate(); err != nil {
		return Envelope{}, err
	}
	return envelope, nil
}

// Validate checks the durable event invariants.
func (e Envelope) Validate() error {
	if strings.TrimSpace(e.ID) == "" {
		return errors.New("event: id is required")
	}
	if strings.TrimSpace(e.Type) == "" {
		return errors.New("event: type is required")
	}
	if e.SchemaVersion <= 0 {
		return errors.New("event: schema_version must be greater than zero")
	}
	if strings.TrimSpace(e.RootID) == "" {
		return errors.New("event: root_id is required")
	}
	if strings.TrimSpace(e.RootType) == "" {
		return errors.New("event: root_type is required")
	}
	if e.RootVersion < 0 {
		return errors.New("event: root_version must not be negative")
	}
	if e.OccurredAt.IsZero() {
		return errors.New("event: occurred_at is required")
	}
	if len(e.Payload) == 0 || !json.Valid(e.Payload) {
		return fmt.Errorf("event: payload must be valid JSON")
	}
	return nil
}
