package infra_test

import (
	"context"
	"errors"
	"testing"
	"time"

	liongo "github.com/darkerjoe/liongo"
	"github.com/darkerjoe/liongo/ddd/event"
	dddmodel "github.com/darkerjoe/liongo/ddd/model"
	"github.com/darkerjoe/liongo/dev/examples/ddd-task/task/infra"
	"github.com/darkerjoe/liongo/internal/x/envx"
)

type messageEvent struct {
	message *infra.OutboxMessage
}

func (e messageEvent) GetName() string          { return e.message.Name }
func (e messageEvent) GetDesc() string          { return "test" }
func (e messageEvent) GetAttr() any             { return e.message }
func (e messageEvent) GetOccurredOn() time.Time { return time.Now() }

type countingSubscriber struct {
	count int
	err   error
}

func (s *countingSubscriber) GetName() string { return "counter" }
func (s *countingSubscriber) GetDesc() string { return "count" }
func (s *countingSubscriber) Handler(event.Event) error {
	if s.err != nil {
		return s.err
	}
	s.count++
	return nil
}

func TestIdempotentSubscriber(t *testing.T) {
	dsn := envx.String("LIONGO_MYSQL_DSN", "")
	if dsn == "" {
		t.Skip("set LIONGO_MYSQL_DSN to run integration test")
	}
	db, err := liongo.NewMysqlWithConf(&liongo.MysqlOpts{Type: "mysql", DSN: dsn})
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()

	const table = "ddd_consumer_events_it"
	if _, err := db.DB().Exec("DROP TABLE IF EXISTS " + table); err != nil {
		t.Fatal(err)
	}
	if _, err := db.DB().Exec(`CREATE TABLE ` + table + ` (
		consumer VARCHAR(128) NOT NULL,
		event_id BIGINT NOT NULL,
		event_name VARCHAR(128) NOT NULL DEFAULT '',
		processed_at DATETIME NOT NULL,
		status VARCHAR(16) NOT NULL DEFAULT 'pending',
		updated_at DATETIME NULL,
		last_error TEXT NULL,
		PRIMARY KEY (consumer, event_id)
	) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4`); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		_, _ = db.DB().Exec("DROP TABLE IF EXISTS " + table)
	})

	counter := &countingSubscriber{}
	subscriber := infra.NewIdempotentSubscriberWithTableAndLease(db, "task-created-logger", counter, table, 0)
	first := messageEvent{message: &infra.OutboxMessage{ID: 1, Name: "TaskWasCreated"}}
	if err := subscriber.Handler(first); err != nil {
		t.Fatal(err)
	}
	if err := subscriber.Handler(first); err != nil {
		t.Fatal(err)
	}
	if counter.count != 1 {
		t.Fatalf("重复事件应只处理一次, count=%d", counter.count)
	}

	second := messageEvent{message: &infra.OutboxMessage{ID: 2, Name: "TaskWasCreated"}}
	if err := subscriber.Handler(second); err != nil {
		t.Fatal(err)
	}
	if counter.count != 2 {
		t.Fatalf("新事件应处理, count=%d", counter.count)
	}

	// 失败后释放幂等键, 允许重试
	counter.err = errors.New("boom")
	failing := messageEvent{message: &infra.OutboxMessage{ID: 3, Name: "TaskWasCreated"}}
	if err := subscriber.Handler(failing); err == nil {
		t.Fatal("应返回错误")
	}
	counter.err = nil
	time.Sleep(1100 * time.Millisecond)
	if err := subscriber.Handler(failing); err != nil {
		t.Fatal(err)
	}
	if counter.count != 3 {
		t.Fatalf("失败重试应执行, count=%d", counter.count)
	}

	// TTL 清理
	if _, err := db.DB().Exec(
		"INSERT INTO " + table + " (consumer,event_id,event_name,processed_at,status,updated_at) VALUES ('old',99,'Old',DATE_SUB(NOW(), INTERVAL 40 DAY),'processed',NOW())"); err != nil {
		t.Fatal(err)
	}
	deleted, err := infra.PurgeConsumerEvents(context.Background(), db, table, 30)
	if err != nil {
		t.Fatal(err)
	}
	if deleted != 1 {
		t.Fatalf("purged = %d", deleted)
	}
}

var _ dddmodel.Subscriber = (*countingSubscriber)(nil)
