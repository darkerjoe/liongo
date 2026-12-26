// +----------------------------------------------------------------------
// | darkerjoe [ TheNightGaveMeBlackEyes,ButIUseThemToSearchForLight ]
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Author: darkerjoe <xujoehall@gmail.com> | <gzxuchao@163.com>
// +----------------------------------------------------------------------
// | Description: Projector MySQL end-to-end test
// +----------------------------------------------------------------------
package projection_test

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"strings"
	"testing"
	"time"

	liongo "github.com/darkerjoe/liongo"
	"github.com/darkerjoe/liongo/core"
	"github.com/darkerjoe/liongo/ddd/domain/event"
	"github.com/darkerjoe/liongo/ddd/infrastructure/eventstore"
	"github.com/darkerjoe/liongo/ddd/infrastructure/projection"
)

type mysqlProjection struct {
	readTable string
}

func (p *mysqlProjection) Name() string { return "mysql-projection" }

func (p *mysqlProjection) Apply(_ context.Context, tx core.Db, record event.Record) error {
	var payload struct {
		Value string `json:"value"`
	}
	if err := json.Unmarshal(record.Payload, &payload); err != nil {
		return err
	}
	_, err := tx.Table(p.readTable).Insert(map[string]any{"value": payload.Value})
	return err
}

func TestMySQLProjectorEndToEnd(t *testing.T) {
	dsn := os.Getenv("LIONGO_MYSQL_DSN")
	if dsn == "" {
		t.Skip("LIONGO_MYSQL_DSN is not set")
	}
	db, err := liongo.NewMysqlWithConf(&liongo.MysqlOpts{Type: "mysql", DSN: dsn})
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	suffix := fmt.Sprintf("%d", time.Now().UnixNano())
	streamTable := "ddd_event_stream_" + suffix
	readTable := "ddd_projection_read_" + suffix
	checkpointTable := "ddd_projection_checkpoints_" + suffix
	ddl := []string{
		strings.Replace(projectorStreamDDL, "ddd_event_stream", streamTable, 1),
		strings.Replace(checkpointDDL, "ddd_projection_checkpoints", checkpointTable, 1),
		"CREATE TABLE `" + readTable + "` (`id` BIGINT NOT NULL AUTO_INCREMENT PRIMARY KEY, `value` VARCHAR(64) NOT NULL) ENGINE=InnoDB",
	}
	for _, statement := range ddl {
		if _, err := db.DB().Exec(statement); err != nil {
			t.Fatal(err)
		}
	}
	defer func() {
		for _, table := range []string{streamTable, readTable, checkpointTable} {
			_, _ = db.DB().Exec("DROP TABLE IF EXISTS `" + table + "`")
		}
	}()

	stream, err := eventstore.NewMySQL(db, streamTable)
	if err != nil {
		t.Fatal(err)
	}
	checkpoints, err := projection.NewMySQLCheckpoints(db, checkpointTable)
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	eventID, _ := event.NewEventID()
	payload, _ := json.Marshal(map[string]string{"value": "projected"})
	if _, err := stream.Append(ctx, nil, "root:task:task-1", 0, []event.Envelope{{
		ID: eventID, Type: "task.created", SchemaVersion: 1,
		RootID: "task-1", RootType: "task", RootVersion: 1,
		OccurredAt: time.Now().UTC(), Payload: payload,
	}}); err != nil {
		t.Fatal(err)
	}
	proj := &mysqlProjection{readTable: readTable}
	projector, err := projection.NewProjector(projection.Options{
		Store: stream, Projection: proj, Checkpoints: checkpoints, DB: db,
		BatchSize: 10, MaxAttempts: 1, Backoff: time.Millisecond,
	})
	if err != nil {
		t.Fatal(err)
	}
	processed, err := projector.RunOnce(ctx)
	if err != nil || processed != 1 {
		t.Fatalf("processed=%d err=%v", processed, err)
	}
	var value string
	if err := db.DB().QueryRow("SELECT `value` FROM `" + readTable + "` WHERE `id` = 1").Scan(&value); err != nil || value != "projected" {
		t.Fatalf("value=%q err=%v", value, err)
	}
	if pos, _ := checkpoints.Load(ctx, proj.Name()); pos != 1 {
		t.Fatalf("checkpoint=%d, want 1", pos)
	}
}

const projectorStreamDDL = "CREATE TABLE IF NOT EXISTS `ddd_event_stream` (" +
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
