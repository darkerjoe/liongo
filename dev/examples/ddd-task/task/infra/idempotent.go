package infra

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/darkerjoe/liongo/core"
	"github.com/darkerjoe/liongo/ddd/event"
	dddmodel "github.com/darkerjoe/liongo/ddd/model"
)

// IdempotentSubscriber 用 (consumer,event_id) 去重 outbox 事件
type IdempotentSubscriber struct {
	db       core.Db
	consumer string
	table    string
	next     dddmodel.Subscriber
	lease    time.Duration
}

// NewIdempotentSubscriber 包装订阅者
func NewIdempotentSubscriber(db core.Db, consumer string, next dddmodel.Subscriber) *IdempotentSubscriber {
	return NewIdempotentSubscriberWithTable(db, consumer, next, "ddd_consumer_events")
}

// NewIdempotentSubscriberWithTable 指定去重表
func NewIdempotentSubscriberWithTable(db core.Db, consumer string, next dddmodel.Subscriber, table string) *IdempotentSubscriber {
	return NewIdempotentSubscriberWithTableAndLease(db, consumer, next, table, 5*time.Minute)
}

// NewIdempotentSubscriberWithTableAndLease 指定去重表与 pending 租约
func NewIdempotentSubscriberWithTableAndLease(db core.Db, consumer string, next dddmodel.Subscriber, table string, lease time.Duration) *IdempotentSubscriber {
	return &IdempotentSubscriber{db: db, consumer: consumer, table: table, next: next, lease: lease}
}

var _ dddmodel.Subscriber = (*IdempotentSubscriber)(nil)

// GetName 返回订阅器名称
func (s *IdempotentSubscriber) GetName() string {
	if s.next != nil {
		return s.next.GetName()
	}
	return s.consumer
}

// GetDesc 返回订阅器说明
func (s *IdempotentSubscriber) GetDesc() string {
	if s.next != nil {
		return s.next.GetDesc()
	}
	return "idempotent subscriber"
}

// Handler 领取幂等键, 成功后标记 processed, 失败保留 pending 以便重试
func (s *IdempotentSubscriber) Handler(current event.Event) error {
	if s.next == nil {
		return errors.New("infra: next subscriber is nil")
	}
	message, ok := current.GetAttr().(*OutboxMessage)
	if !ok || message.ID <= 0 || s.db == nil {
		return s.next.Handler(current)
	}

	claimed, err := s.claim(message)
	if err != nil {
		return err
	}
	if !claimed {
		return nil
	}

	if err := s.next.Handler(current); err != nil {
		_, _ = s.db.DB().Exec(
			"UPDATE "+s.table+" SET status='pending', updated_at=NOW(), last_error=? WHERE consumer=? AND event_id=?",
			err.Error(), s.consumer, message.ID)
		return err
	}
	_, err = s.db.DB().Exec(
		"UPDATE "+s.table+" SET status='processed', processed_at=NOW(), updated_at=NOW(), last_error=NULL WHERE consumer=? AND event_id=?",
		s.consumer, message.ID)
	return err
}

func (s *IdempotentSubscriber) claim(message *OutboxMessage) (bool, error) {
	result, err := s.db.DB().Exec(
		"INSERT IGNORE INTO "+s.table+
			" (consumer, event_id, event_name, processed_at, status, updated_at) VALUES (?, ?, ?, NOW(), 'pending', NOW())",
		s.consumer, message.ID, message.Name)
	if err != nil {
		return false, fmt.Errorf("infra: claim consumer event: %w", err)
	}
	affected, err := result.RowsAffected()
	if err != nil {
		return false, err
	}
	if affected > 0 {
		return true, nil
	}

	var status string
	var updatedAt *time.Time
	if err := s.db.DB().QueryRow(
		"SELECT status, updated_at FROM "+s.table+" WHERE consumer=? AND event_id=?",
		s.consumer, message.ID).Scan(&status, &updatedAt); err != nil {
		return false, err
	}
	if status == "processed" {
		return false, nil
	}
	if s.lease > 0 && updatedAt != nil && time.Since(*updatedAt) < s.lease {
		return false, nil
	}
	query := "UPDATE " + s.table + " SET updated_at=NOW() WHERE consumer=? AND event_id=? AND status='pending'"
	args := []any{s.consumer, message.ID}
	if s.lease > 0 {
		query += " AND (updated_at IS NULL OR updated_at < ?)"
		args = append(args, time.Now().Add(-s.lease))
	}
	result, err = s.db.DB().Exec(query, args...)
	if err != nil {
		return false, err
	}
	affected, err = result.RowsAffected()
	if err != nil {
		return false, err
	}
	return affected > 0, nil
}

// PurgeConsumerEvents 清理已处理与过期 pending 的幂等记录
func PurgeConsumerEvents(ctx context.Context, db core.Db, table string, days int) (int64, error) {
	if days <= 0 {
		days = 30
	}
	if ctx == nil {
		ctx = context.Background()
	}
	result, err := db.DB().ExecContext(ctx,
		"DELETE FROM "+table+
			" WHERE (status='processed' AND processed_at < DATE_SUB(NOW(), INTERVAL ? DAY))"+
			" OR (status='pending' AND updated_at < DATE_SUB(NOW(), INTERVAL ? DAY))",
		days, days)
	if err != nil {
		return 0, err
	}
	return result.RowsAffected()
}
