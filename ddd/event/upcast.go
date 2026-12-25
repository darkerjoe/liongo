// +----------------------------------------------------------------------
// | darkerjoe [ TheNightGaveMeBlackEyes,ButIUseThemToSearchForLight ]
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Author: darkerjoe <xujoehall@gmail.com> | <gzxuchao@163.com>
// +----------------------------------------------------------------------
// | Description: Event schema upcasting
// +----------------------------------------------------------------------
package event

import "fmt"

// Upcaster converts an event envelope from one schema version to the next.
type Upcaster interface {
	Type() string
	FromVersion() int
	Upcast(envelope Envelope) (Envelope, error)
}

// Upcast applies matching upcasters until no further conversion is available.
// Identity and occurred_at are preserved; the schema version advances by one
// per step.
func Upcast(envelope Envelope, upcasters []Upcaster) (Envelope, error) {
	current := envelope
	for i := 0; i < 100; i++ {
		applied := false
		for _, upcaster := range upcasters {
			if upcaster == nil || upcaster.Type() != current.Type || upcaster.FromVersion() != current.SchemaVersion {
				continue
			}
			next, err := upcaster.Upcast(current)
			if err != nil {
				return Envelope{}, fmt.Errorf("event: upcast %s v%d: %w", current.Type, current.SchemaVersion, err)
			}
			next.ID = current.ID
			next.Type = current.Type
			next.RootID = current.RootID
			next.RootType = current.RootType
			next.RootVersion = current.RootVersion
			next.OccurredAt = current.OccurredAt
			next.SchemaVersion = current.SchemaVersion + 1
			if err := next.Validate(); err != nil {
				return Envelope{}, fmt.Errorf("event: upcast result: %w", err)
			}
			current = next
			applied = true
			break
		}
		if !applied {
			return current, nil
		}
	}
	return Envelope{}, fmt.Errorf("event: upcast chain exceeded 100 steps for %s", current.Type)
}
