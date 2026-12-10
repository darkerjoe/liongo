package infra

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"log"
	"time"

	"github.com/darkerjoe/liongo/core"
	"github.com/darkerjoe/liongo/ddd/event"
	dddmodel "github.com/darkerjoe/liongo/ddd/model"
)

// RelayOptions outbox 投递参数
type RelayOptions struct {
	Limit       int
	MaxAttempts int
	Lease       time.Duration
	Backoff     time.Duration
	DeadTable   string
}

// DefaultRelayOptions 默认参数
func DefaultRelayOptions() RelayOptions {
	return RelayOptions{
		Limit:       100,
		MaxAttempts: 5,
		Lease:       30 * time.Second,
		Backoff:     time.Second,
	}
}

// Relay 投递一批未发布的 outbox 事件
func Relay(ctx context.Context, db core.Db, publisher dddmodel.Publisher, limit int) (int, error) {
	opts := DefaultRelayOptions()
	opts.Limit = limit
	return RelayWithOptions(ctx, db, publisher, "ddd_event_outbox", opts)
}

// RelayWithTable 指定 outbox 表投递
func RelayWithTable(ctx context.Context, db core.Db, publisher dddmodel.Publisher, table string, limit int) (int, error) {
	opts := DefaultRelayOptions()
	opts.Limit = limit
	opts.DeadTable = table + "_dead"
	return RelayWithOptions(ctx, db, publisher, table, opts)
}

// RelayWithOptions 使用租约领取事件, 多实例安全
func RelayWithOptions(ctx context.Context, db core.Db, publisher dddmodel.Publisher, table string, opts RelayOptions) (int, error) {
	if opts.Limit <= 0 {
		opts.Limit = 100
	}
	if opts.MaxAttempts <= 0 {
		opts.MaxAttempts = 5
	}
	if opts.Lease <= 0 {
		opts.Lease = 30 * time.Second
	}
	if opts.DeadTable == "" {
		opts.DeadTable = table + "_dead"
	}
	if ctx == nil {
		ctx = context.Background()
	}

	if err := moveDead(ctx, db, table, opts); err != nil {
		return 0, err
	}

	token := newRelayToken()
	leaseSeconds := int(opts.Lease / time.Second)
	if leaseSeconds < 1 {
		leaseSeconds = 1
	}
	claimSQL := fmt.Sprintf(`UPDATE %s
		SET locked_by=?, locked_until=DATE_ADD(NOW(), INTERVAL ? SECOND), attempts=attempts+1
		WHERE published_at IS NULL
		  AND (locked_until IS NULL OR locked_until < NOW())
		  AND (next_attempt_at IS NULL OR next_attempt_at <= NOW())
		  AND attempts < ?
		ORDER BY id LIMIT %d`, table, opts.Limit)
	if _, err := db.DB().ExecContext(ctx, claimSQL, token, leaseSeconds, opts.MaxAttempts); err != nil {
		return 0, err
	}

	rows, err := db.DB().QueryContext(ctx,
		"SELECT id, event_name, payload, occurred_at, attempts FROM "+table+
			" WHERE locked_by=? AND published_at IS NULL ORDER BY id", token)
	if err != nil {
		return 0, err
	}

	type pending struct {
		id         int64
		name       string
		payload    []byte
		occurredAt time.Time
		attempts   int
	}
	items := make([]pending, 0, opts.Limit)
	for rows.Next() {
		var item pending
		if err := rows.Scan(&item.id, &item.name, &item.payload, &item.occurredAt, &item.attempts); err != nil {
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
		if err := publishPending(ctx, db, publisher, table, opts, item.id, item.name, item.payload, item.occurredAt, item.attempts); err != nil {
			return published, err
		}
		if currentPublished(ctx, db, table, item.id) {
			published++
		}
	}
	return published, nil
}

func publishPending(
	ctx context.Context,
	db core.Db,
	publisher dddmodel.Publisher,
	table string,
	opts RelayOptions,
	id int64,
	name string,
	payload []byte,
	occurredAt time.Time,
	attempts int,
) error {
	var attr any
	if err := json.Unmarshal(payload, &attr); err != nil {
		return failEvent(ctx, db, table, opts, id, attempts, err)
	}

	var publishErrs []error
	if publisher != nil {
		current := &outboxEvent{id: id, name: name, attr: attr, occurredAt: occurredAt}
		entity := publishedEntity{events: []event.Event{current}}
		publishErrs = publisher.Publish(entity)
	}
	if len(publishErrs) > 0 {
		message := ""
		for _, publishErr := range publishErrs {
			message += publishErr.Error() + "; "
		}
		return failEvent(ctx, db, table, opts, id, attempts, fmt.Errorf("%s", message))
	}
	_, err := db.DB().ExecContext(ctx,
		"UPDATE "+table+" SET published_at=NOW(), locked_by=NULL, locked_until=NULL, last_error=NULL WHERE id=?", id)
	return err
}

func failEvent(ctx context.Context, db core.Db, table string, opts RelayOptions, id int64, attempts int, cause error) error {
	if attempts >= opts.MaxAttempts {
		return moveOneDead(ctx, db, table, opts, id, cause)
	}
	backoff := opts.Backoff
	if backoff <= 0 {
		backoff = time.Second
	}
	delay := int(backoff/time.Second) * attempts
	if delay < 1 {
		delay = 1
	}
	if delay > 3600 {
		delay = 3600
	}
	_, err := db.DB().ExecContext(ctx,
		"UPDATE "+table+" SET locked_by=NULL, locked_until=NULL, next_attempt_at=DATE_ADD(NOW(), INTERVAL ? SECOND), last_error=? WHERE id=?",
		delay, cause.Error(), id)
	return err
}

func moveDead(ctx context.Context, db core.Db, table string, opts RelayOptions) error {
	condition := fmt.Sprintf(`published_at IS NULL AND attempts >= %d
		AND (locked_until IS NULL OR locked_until < NOW())`, opts.MaxAttempts)
	if _, err := db.DB().ExecContext(ctx, fmt.Sprintf(`INSERT IGNORE INTO %s
		(id, event_name, payload, occurred_at, attempts, last_error, failed_at)
		SELECT id, event_name, payload, occurred_at, attempts, last_error, NOW()
		FROM %s WHERE %s`, opts.DeadTable, table, condition)); err != nil {
		return err
	}
	_, err := db.DB().ExecContext(ctx,
		fmt.Sprintf("DELETE FROM %s WHERE %s", table, condition))
	return err
}

func moveOneDead(ctx context.Context, db core.Db, table string, opts RelayOptions, id int64, cause error) error {
	if _, err := db.DB().ExecContext(ctx, fmt.Sprintf(`INSERT IGNORE INTO %s
		(id, event_name, payload, occurred_at, attempts, last_error, failed_at)
		SELECT id, event_name, payload, occurred_at, attempts, ?, NOW()
		FROM %s WHERE id=?`, opts.DeadTable, table), cause.Error(), id); err != nil {
		return err
	}
	_, err := db.DB().ExecContext(ctx, "DELETE FROM "+table+" WHERE id=?", id)
	return err
}

func currentPublished(ctx context.Context, db core.Db, table string, id int64) bool {
	var publishedAt any
	if err := db.DB().QueryRowContext(ctx, "SELECT published_at FROM "+table+" WHERE id=?", id).Scan(&publishedAt); err != nil {
		return false
	}
	return publishedAt != nil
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

func newRelayToken() string {
	buffer := make([]byte, 8)
	if _, err := rand.Read(buffer); err != nil {
		return fmt.Sprintf("%d", time.Now().UnixNano())
	}
	return hex.EncodeToString(buffer)
}

type OutboxMessage struct {
	ID         int64
	Name       string
	Payload    any
	OccurredAt time.Time
}

type outboxEvent struct {
	id         int64
	name       string
	attr       any
	occurredAt time.Time
}

func (e *outboxEvent) GetName() string { return e.name }
func (e *outboxEvent) GetDesc() string { return "outbox event" }
func (e *outboxEvent) GetAttr() any {
	return &OutboxMessage{ID: e.id, Name: e.name, Payload: e.attr, OccurredAt: e.occurredAt}
}
func (e *outboxEvent) GetOccurredOn() time.Time { return e.occurredAt }

type publishedEntity struct {
	dddmodel.Entity
	events []event.Event
}

func (e publishedEntity) GetEvents() []event.Event { return e.events }
