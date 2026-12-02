package infra

import (
	"errors"
	"fmt"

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
}

// NewIdempotentSubscriber 包装订阅者
func NewIdempotentSubscriber(db core.Db, consumer string, next dddmodel.Subscriber) *IdempotentSubscriber {
	return NewIdempotentSubscriberWithTable(db, consumer, next, "ddd_consumer_events")
}

// NewIdempotentSubscriberWithTable 指定去重表
func NewIdempotentSubscriberWithTable(db core.Db, consumer string, next dddmodel.Subscriber, table string) *IdempotentSubscriber {
	return &IdempotentSubscriber{db: db, consumer: consumer, next: next, table: table}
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

// Handler 先抢占幂等键, 成功后保留, 失败删除以便重试
func (s *IdempotentSubscriber) Handler(current event.Event) error {
	if s.next == nil {
		return errors.New("infra: next subscriber is nil")
	}
	message, ok := current.GetAttr().(*OutboxMessage)
	if !ok || message.ID <= 0 || s.db == nil {
		return s.next.Handler(current)
	}

	result, err := s.db.DB().Exec(
		"INSERT IGNORE INTO "+s.table+" (consumer, event_id, event_name, processed_at) VALUES (?, ?, ?, NOW())",
		s.consumer, message.ID, message.Name)
	if err != nil {
		return fmt.Errorf("infra: claim consumer event: %w", err)
	}
	affected, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if affected == 0 {
		return nil
	}

	if err := s.next.Handler(current); err != nil {
		_, _ = s.db.DB().Exec("DELETE FROM "+s.table+" WHERE consumer=? AND event_id=?", s.consumer, message.ID)
		return err
	}
	return nil
}
