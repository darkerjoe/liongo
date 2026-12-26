// +----------------------------------------------------------------------
// | darkerjoe [ TheNightGaveMeBlackEyes,ButIUseThemToSearchForLight ]
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Author: darkerjoe <xujoehall@gmail.com> | <gzxuchao@163.com>
// +----------------------------------------------------------------------
// | Description: Repository event stream integration tests
// +----------------------------------------------------------------------
package repository_test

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
	"github.com/darkerjoe/liongo/ddd/domain/model"
	"github.com/darkerjoe/liongo/ddd/infrastructure/eventstore"
	"github.com/darkerjoe/liongo/ddd/infrastructure/projection"
	"github.com/darkerjoe/liongo/ddd/infrastructure/repository"
)

type repoEntity struct{ model.EntityBase }

type repoEvent struct {
	Value string `json:"value"`
}

func (repoEvent) GetName() string          { return "task.changed" }
func (repoEvent) GetDesc() string          { return "task changed" }
func (e repoEvent) GetAttr() any           { return e }
func (repoEvent) GetOccurredOn() time.Time { return time.Now().UTC() }

type repoProjection struct {
	readTable string
	fail      bool
}

func (p *repoProjection) Name() string { return "repo-checkpoint" }

func (p *repoProjection) Apply(_ context.Context, tx core.Db, record event.Record) error {
	if p.fail {
		return errors.New("injected projection failure")
	}
	payload := struct {
		Value string `json:"value"`
	}{}
	if err := json.Unmarshal(record.Payload, &payload); err != nil {
		return err
	}
	_, err := tx.Table(p.readTable).Insert(map[string]any{"value": payload.Value})
	return err
}

func TestRepositorySaveWithEventsAndProjection(t *testing.T) {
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
	aggregateTable := "ddd_repo_aggregate_" + suffix
	readTable := "ddd_repo_read_" + suffix
	streamTable := "ddd_event_stream_" + suffix
	checkpointTable := "ddd_projection_checkpoints_" + suffix
	ddl := []string{
		"CREATE TABLE `" + aggregateTable + "` (`id` BIGINT NOT NULL AUTO_INCREMENT PRIMARY KEY, `value` VARCHAR(64) NOT NULL, `version` BIGINT NOT NULL DEFAULT 0) ENGINE=InnoDB",
		"CREATE TABLE `" + readTable + "` (`id` BIGINT NOT NULL AUTO_INCREMENT PRIMARY KEY, `value` VARCHAR(64) NOT NULL) ENGINE=InnoDB",
		strings.Replace(repoEventStreamDDL, "ddd_event_stream", streamTable, 1),
		strings.Replace(repoCheckpointDDL, "ddd_projection_checkpoints", checkpointTable, 1),
	}
	for _, statement := range ddl {
		if _, err := db.DB().Exec(statement); err != nil {
			t.Fatal(err)
		}
	}
	defer func() {
		for _, table := range []string{aggregateTable, readTable, streamTable, checkpointTable} {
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
	repo := repository.NewRepositoryFactory(db, aggregateTable)
	repo.EventStore = stream
	repo.Checkpoints = checkpoints

	ctx := context.Background()
	entity := &repoEntity{}
	entity.Initialize(map[string]any{"id": 101, "value": "one", "version": 0})
	rootID, _ := event.NewEventID()
	if _, ok := entity.InsEntityId(rootID); !ok {
		t.Fatal("invalid root id")
	}
	if err := entity.RecordEvent(entity, repoEvent{Value: "one"}); err != nil {
		t.Fatal(err)
	}
	if err := repo.Save(ctx, entity); err != nil {
		t.Fatal(err)
	}
	if len(entity.GetEvents()) != 0 || entity.GetVersion() != 1 {
		t.Fatalf("events=%d version=%d", len(entity.GetEvents()), entity.GetVersion())
	}
	var value string
	if err := db.DB().QueryRow("SELECT `value` FROM `" + aggregateTable + "` WHERE `id` = 101").Scan(&value); err != nil || value != "one" {
		t.Fatalf("aggregate value=%q err=%v", value, err)
	}
	records, err := stream.ReadStream(ctx, event.StreamName(aggregateTable, rootID), 0, 10)
	if err != nil || len(records) != 1 || records[0].RootVersion != 1 {
		t.Fatalf("records=%+v err=%v", records, err)
	}

	entity.GetEntityAttr()["value"] = "one-updated"
	if err := entity.RecordEvent(entity, repoEvent{Value: "one-updated"}); err != nil {
		t.Fatal(err)
	}
	if err := repo.Save(ctx, entity); err != nil {
		t.Fatal(err)
	}
	if entity.GetVersion() != 2 {
		t.Fatalf("version=%d, want 2", entity.GetVersion())
	}
	var version int64
	if err := db.DB().QueryRow("SELECT `version` FROM `" + aggregateTable + "` WHERE `id` = 101").Scan(&version); err != nil || version != 2 {
		t.Fatalf("aggregate version=%d err=%v", version, err)
	}

	stale := &repoEntity{}
	stale.Initialize(map[string]any{"id": 101, "value": "stale", "version": 1})
	if _, ok := stale.InsEntityId(rootID); !ok {
		t.Fatal("invalid stale root id")
	}
	if err := stale.RecordEvent(stale, repoEvent{Value: "stale"}); err != nil {
		t.Fatal(err)
	}
	if err := repo.Save(ctx, stale); !errors.Is(err, repository.ErrVersionConflict) {
		t.Fatalf("stale save err=%v", err)
	}
	if len(stale.GetEvents()) != 1 {
		t.Fatalf("stale events=%d, want 1", len(stale.GetEvents()))
	}

	latest, err := stream.ReadStream(ctx, event.StreamName(aggregateTable, rootID), 0, 10)
	if err != nil || len(latest) != 2 {
		t.Fatalf("latest records=%+v err=%v", latest, err)
	}

	projected := &repoEntity{}
	projected.Initialize(map[string]any{"id": 102, "value": "two", "version": 0})
	projectedID, _ := event.NewEventID()
	if _, ok := projected.InsEntityId(projectedID); !ok {
		t.Fatal("invalid projected root id")
	}
	if err := projected.RecordEvent(projected, repoEvent{Value: "two"}); err != nil {
		t.Fatal(err)
	}
	proj := &repoProjection{readTable: readTable}
	if err := repo.Save(ctx, projected, proj); err != nil {
		t.Fatal(err)
	}
	if err := db.DB().QueryRow("SELECT `value` FROM `" + readTable + "` WHERE `id` = 1").Scan(&value); err != nil || value != "two" {
		t.Fatalf("read value=%q err=%v", value, err)
	}
	if pos, _ := checkpoints.Load(ctx, proj.Name()); pos != latest[len(latest)-1].Position+1 {
		t.Fatalf("checkpoint=%d, want %d", pos, latest[len(latest)-1].Position+1)
	}

	failed := &repoEntity{}
	failed.Initialize(map[string]any{"id": 103, "value": "three", "version": 0})
	failedID, _ := event.NewEventID()
	if _, ok := failed.InsEntityId(failedID); !ok {
		t.Fatal("invalid failed root id")
	}
	if err := failed.RecordEvent(failed, repoEvent{Value: "three"}); err != nil {
		t.Fatal(err)
	}
	if err := repo.Save(ctx, failed, &repoProjection{readTable: readTable, fail: true}); err == nil {
		t.Fatal("expected projection error")
	}
	var count int
	if err := db.DB().QueryRow("SELECT COUNT(*) FROM `" + aggregateTable + "` WHERE `id` = 103").Scan(&count); err != nil || count != 0 {
		t.Fatalf("failed aggregate count=%d err=%v", count, err)
	}
	if len(failed.GetEvents()) != 1 {
		t.Fatalf("failed entity events=%d, want 1", len(failed.GetEvents()))
	}
	records, err = stream.ReadStream(ctx, event.StreamName(aggregateTable, failedID), 0, 10)
	if err != nil || len(records) != 0 {
		t.Fatalf("failed stream records=%+v err=%v", records, err)
	}
}

const repoEventStreamDDL = "CREATE TABLE IF NOT EXISTS `ddd_event_stream` (" +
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

const repoCheckpointDDL = "CREATE TABLE IF NOT EXISTS `ddd_projection_checkpoints` (" +
	"`projection` VARCHAR(255) NOT NULL," +
	"`position` BIGINT NOT NULL DEFAULT 0," +
	"`lease_owner` VARCHAR(255) NOT NULL DEFAULT ''," +
	"`lease_until` DATETIME(6) NULL," +
	"`updated_at` DATETIME(6) NOT NULL DEFAULT CURRENT_TIMESTAMP(6)," +
	"PRIMARY KEY (`projection`)" +
	") ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;"
