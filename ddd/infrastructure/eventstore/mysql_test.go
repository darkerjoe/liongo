// +----------------------------------------------------------------------
// | darkerjoe [ TheNightGaveMeBlackEyes,ButIUseThemToSearchForLight ]
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Author: darkerjoe <xujoehall@gmail.com> | <gzxuchao@163.com>
// +----------------------------------------------------------------------
// | Description: MySQL event stream integration tests
// +----------------------------------------------------------------------
package eventstore_test

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"strings"
	"testing"
	"time"

	liongo "github.com/darkerjoe/liongo"
	"github.com/darkerjoe/liongo/core"
	"github.com/darkerjoe/liongo/ddd/domain/event"
	"github.com/darkerjoe/liongo/ddd/infrastructure/eventstore"
)

func mysqlEventID(t *testing.T) string {
	t.Helper()
	id, err := event.NewEventID()
	if err != nil {
		t.Fatal(err)
	}
	return id
}

func mysqlEnvelope(id string) event.Envelope {
	return event.Envelope{
		ID: id, Type: "task.created", SchemaVersion: 1,
		RootID: "task-1", RootType: "task", RootVersion: 1,
		OccurredAt: time.Now().UTC(), Payload: json.RawMessage(`{"id":"task-1"}`),
		Metadata: map[string]string{"trace_id": "trace-1"},
	}
}

func TestMySQLStoreAppendReadAndRollback(t *testing.T) {
	dsn := os.Getenv("LIONGO_MYSQL_DSN")
	if dsn == "" {
		t.Skip("LIONGO_MYSQL_DSN is not set")
	}
	db, err := liongo.NewMysqlWithConf(&liongo.MysqlOpts{Type: "mysql", DSN: dsn})
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()

	table := fmt.Sprintf("ddd_event_stream_test_%d", time.Now().UnixNano())
	if _, err := db.DB().Exec(strings.Replace(eventStreamDDL, "ddd_event_stream", table, 1)); err != nil {
		t.Fatal(err)
	}
	defer db.DB().Exec("DROP TABLE IF EXISTS " + table)

	store, err := eventstore.NewMySQL(db, table)
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	stream := "root:task:task-1"

	records, err := store.Append(ctx, nil, stream, 0, []event.Envelope{
		mysqlEnvelope(mysqlEventID(t)), mysqlEnvelope(mysqlEventID(t)),
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(records) != 2 || records[0].Position == 0 || records[1].StreamVersion != 2 {
		t.Fatalf("records=%+v", records)
	}
	read, err := store.Read(ctx, 0, 10)
	if err != nil || len(read) != 2 {
		t.Fatalf("read=%+v err=%v", read, err)
	}
	var payload struct {
		ID string `json:"id"`
	}
	if err := json.Unmarshal(read[0].Payload, &payload); err != nil || payload.ID != "task-1" || read[0].Metadata["trace_id"] != "trace-1" {
		t.Fatalf("decoded event=%+v", read[0])
	}

	rollbackErr := errors.New("rollback")
	rollbackStream := "root:task:rollback"
	err = db.Transaction(func(tx core.Db) error {
		if _, err := store.Append(ctx, tx, rollbackStream, 0, []event.Envelope{mysqlEnvelope(mysqlEventID(t))}); err != nil {
			return err
		}
		return rollbackErr
	})
	if !errors.Is(err, rollbackErr) {
		t.Fatalf("transaction error=%v", err)
	}
	rolledBack, err := store.ReadStream(ctx, rollbackStream, 0, 10)
	if err != nil || len(rolledBack) != 0 {
		t.Fatalf("rollback stream=%+v err=%v", rolledBack, err)
	}

	if _, err := store.Append(ctx, nil, stream, 2, []event.Envelope{mysqlEnvelope(mysqlEventID(t))}); err != nil {
		t.Fatalf("append expected current version: %v", err)
	}
	if _, err := store.Append(ctx, nil, stream, 2, []event.Envelope{mysqlEnvelope(mysqlEventID(t))}); !errors.Is(err, eventstore.ErrVersionConflict) {
		t.Fatalf("version conflict error=%v", err)
	}
	duplicateID := records[0].ID
	if _, err := store.Append(ctx, nil, "root:task:task-2", 0, []event.Envelope{mysqlEnvelope(duplicateID)}); !errors.Is(err, eventstore.ErrDuplicateEvent) {
		t.Fatalf("duplicate id error=%v", err)
	}
}

const eventStreamDDL = "CREATE TABLE IF NOT EXISTS `ddd_event_stream` (" +
	"`position` BIGINT UNSIGNED NOT NULL AUTO_INCREMENT," +
	"`event_id` CHAR(36) NOT NULL," +
	"`stream` VARCHAR(255) NOT NULL," +
	"`stream_version` BIGINT NOT NULL," +
	"`root_id` VARCHAR(128) NOT NULL," +
	"`root_type` VARCHAR(128) NOT NULL," +
	"`root_version` BIGINT NOT NULL DEFAULT 0," +
	"`event_type` VARCHAR(255) NOT NULL," +
	"`schema_version` INT NOT NULL DEFAULT 1," +
	"`payload` JSON NOT NULL," +
	"`metadata` JSON NULL," +
	"`occurred_at` DATETIME(6) NOT NULL," +
	"`created_at` DATETIME(6) NOT NULL DEFAULT CURRENT_TIMESTAMP(6)," +
	"PRIMARY KEY (`position`)," +
	"UNIQUE KEY `uk_ddd_event_stream_event_id` (`event_id`)," +
	"UNIQUE KEY `uk_ddd_event_stream_stream_version` (`stream`, `stream_version`)" +
	") ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;"
