package infra

import (
	"context"
	"encoding/json"
	"log"
	"time"

	"github.com/darkerjoe/liongo/core"
	"github.com/darkerjoe/liongo/ddd/event"
	dddmodel "github.com/darkerjoe/liongo/ddd/model"
)

// Relay 投递一批未发布的 outbox 事件
func Relay(ctx context.Context, db core.Db, publisher dddmodel.Publisher, limit int) (int, error) {
	return RelayWithTable(ctx, db, publisher, "ddd_event_outbox", limit)
}

// RelayWithTable 指定 outbox 表投递
func RelayWithTable(ctx context.Context, db core.Db, publisher dddmodel.Publisher, table string, limit int) (int, error) {
	if limit <= 0 {
		limit = 100
	}
	if ctx == nil {
		ctx = context.Background()
	}
	rows, err := db.DB().QueryContext(ctx,
		"SELECT id, event_name, payload, occurred_at FROM "+table+
			" WHERE published_at IS NULL ORDER BY id LIMIT ?", limit)
	if err != nil {
		return 0, err
	}

	type pending struct {
		id         int64
		name       string
		payload    []byte
		occurredAt time.Time
	}
	items := make([]pending, 0, limit)
	for rows.Next() {
		var item pending
		if err := rows.Scan(&item.id, &item.name, &item.payload, &item.occurredAt); err != nil {
			rows.Close()
			return 0, err
		}
		items = append(items, item)
	}
	if err := rows.Err(); err != nil {
		rows.Close()
		return 0, err
	}
	rows.Close()

	published := 0
	for _, item := range items {
		var attr any
		if err := json.Unmarshal(item.payload, &attr); err != nil {
			_, _ = db.DB().ExecContext(ctx,
				"UPDATE "+table+" SET attempts=attempts+1, last_error=? WHERE id=?", err.Error(), item.id)
			continue
		}
		current := &outboxEvent{name: item.name, attr: attr, occurredAt: item.occurredAt}
		entity := publishedEntity{events: []event.Event{current}}
		if publisher != nil {
			if errs := publisher.Publish(entity); len(errs) > 0 {
				message := ""
				for _, publishErr := range errs {
					message += publishErr.Error() + "; "
				}
				_, _ = db.DB().ExecContext(ctx,
					"UPDATE "+table+" SET attempts=attempts+1, last_error=? WHERE id=?", message, item.id)
				continue
			}
		}
		if _, err := db.DB().ExecContext(ctx,
			"UPDATE "+table+" SET published_at=NOW(), last_error=NULL WHERE id=?", item.id); err != nil {
			return published, err
		}
		published++
	}
	return published, nil
}

// RunRelay 周期投递 outbox, 直到 ctx 取消
func RunRelay(ctx context.Context, db core.Db, publisher dddmodel.Publisher, interval time.Duration) {
	if interval <= 0 {
		interval = 2 * time.Second
	}
	ticker := time.NewTicker(interval)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			if count, err := Relay(ctx, db, publisher, 100); err != nil {
				log.Printf("outbox relay error: %v", err)
			} else if count > 0 {
				log.Printf("outbox relay published %d events", count)
			}
		}
	}
}

type outboxEvent struct {
	name       string
	attr       any
	occurredAt time.Time
}

func (e *outboxEvent) GetName() string          { return e.name }
func (e *outboxEvent) GetDesc() string          { return "outbox event" }
func (e *outboxEvent) GetAttr() any             { return e.attr }
func (e *outboxEvent) GetOccurredOn() time.Time { return e.occurredAt }

type publishedEntity struct {
	dddmodel.Entity
	events []event.Event
}

func (e publishedEntity) GetEvents() []event.Event { return e.events }
