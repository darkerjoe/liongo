package infra_test

import (
	"context"
	"strings"
	"testing"
	"time"

	liongo "github.com/darkerjoe/liongo"
	"github.com/darkerjoe/liongo/ddd/event"
	dddmodel "github.com/darkerjoe/liongo/ddd/model"
	"github.com/darkerjoe/liongo/dev/examples/ddd-task/task/domain"
	"github.com/darkerjoe/liongo/dev/examples/ddd-task/task/infra"
	"github.com/darkerjoe/liongo/internal/x/envx"
)

type recordingPublisher struct {
	events []event.Event
}

func (p *recordingPublisher) Publish(entity dddmodel.Entity) []error {
	p.events = append(p.events, entity.GetEvents()...)
	return nil
}

type failingPublisher struct{}

func (failingPublisher) Publish(dddmodel.Entity) []error {
	return []error{context.Canceled}
}

func TestRelayOutbox(t *testing.T) {
	dsn := envx.String("LIONGO_MYSQL_DSN", "")
	if dsn == "" {
		t.Skip("set LIONGO_MYSQL_DSN to run integration test")
	}
	db, err := liongo.NewMysqlWithConf(&liongo.MysqlOpts{Type: "mysql", DSN: dsn})
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()

	const table = "ddd_tasks_outbox_it"
	const deadTable = table + "_outbox_dead"
	for _, name := range []string{table, table + "_views", table + "_outbox", deadTable} {
		if _, err := db.DB().Exec("DROP TABLE IF EXISTS " + name); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := db.DB().Exec(`CREATE TABLE ` + table + ` (
		id VARCHAR(64) NOT NULL, title VARCHAR(128) NOT NULL DEFAULT '',
		status VARCHAR(32) NOT NULL DEFAULT 'todo',
		created_at DATETIME NOT NULL, updated_at DATETIME NOT NULL,
		deleted_at DATETIME NULL, version BIGINT NOT NULL DEFAULT 0,
		PRIMARY KEY (id)
	) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4`); err != nil {
		t.Fatal(err)
	}
	if _, err := db.DB().Exec(`CREATE TABLE ` + table + `_views (
		id VARCHAR(64) NOT NULL, title VARCHAR(128) NOT NULL DEFAULT '',
		status VARCHAR(32) NOT NULL DEFAULT 'todo',
		created_at DATETIME NOT NULL, updated_at DATETIME NOT NULL,
		version BIGINT NOT NULL DEFAULT 0,
		PRIMARY KEY (id)
	) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4`); err != nil {
		t.Fatal(err)
	}
	if _, err := db.DB().Exec(`CREATE TABLE ` + table + `_outbox (
		id BIGINT NOT NULL AUTO_INCREMENT, event_name VARCHAR(128) NOT NULL,
		payload TEXT NOT NULL, occurred_at DATETIME NOT NULL,
		published_at DATETIME NULL, attempts INT NOT NULL DEFAULT 0,
		last_error TEXT NULL, locked_by VARCHAR(64) NULL,
		locked_until DATETIME NULL, next_attempt_at DATETIME NULL,
		PRIMARY KEY (id)
	) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4`); err != nil {
		t.Fatal(err)
	}
	if _, err := db.DB().Exec(`CREATE TABLE ` + deadTable + ` (
		id BIGINT NOT NULL, event_name VARCHAR(128) NOT NULL,
		payload TEXT NOT NULL, occurred_at DATETIME NOT NULL,
		attempts INT NOT NULL, last_error TEXT NULL,
		failed_at DATETIME NOT NULL, PRIMARY KEY (id)
	) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4`); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		for _, name := range []string{table, table + "_views", table + "_outbox", deadTable} {
			_, _ = db.DB().Exec("DROP TABLE IF EXISTS " + name)
		}
	})

	repo, err := infra.NewRepositoryWithTable(db, table)
	if err != nil {
		t.Fatal(err)
	}
	projection, err := infra.NewTaskProjectionWithTable(db, table+"_views")
	if err != nil {
		t.Fatal(err)
	}
	task, err := domain.NewTask("outbox task", "todo")
	if err != nil {
		t.Fatal(err)
	}
	if err := repo.Save(context.Background(), task, projection, task.GetEvents()); err != nil {
		t.Fatal(err)
	}

	publisher := &recordingPublisher{}
	published, err := infra.RelayWithTable(context.Background(), db, publisher, table+"_outbox", 10)
	if err != nil {
		t.Fatal(err)
	}
	if published != 1 || len(publisher.events) != 1 || publisher.events[0].GetName() != "TaskWasCreated" {
		t.Fatalf("published=%d events=%+v", published, publisher.events)
	}

	var pending int
	if err := db.DB().QueryRow("SELECT COUNT(*) FROM " + table + "_outbox WHERE published_at IS NULL").Scan(&pending); err != nil {
		t.Fatal(err)
	}
	if pending != 0 {
		t.Fatalf("pending = %d", pending)
	}

	// 失败后进入死信
	failedTask, err := domain.NewTask("dead task", "todo")
	if err != nil {
		t.Fatal(err)
	}
	if err := repo.Save(context.Background(), failedTask, projection, failedTask.GetEvents()); err != nil {
		t.Fatal(err)
	}
	if _, err := infra.RelayWithOptions(context.Background(), db, failingPublisher{}, table+"_outbox", infra.RelayOptions{
		Limit:       10,
		MaxAttempts: 1,
		Lease:       30 * time.Second,
		Backoff:     0,
		DeadTable:   deadTable,
	}); err != nil {
		t.Fatal(err)
	}
	var dead int
	if err := db.DB().QueryRow("SELECT COUNT(*) FROM " + deadTable).Scan(&dead); err != nil {
		t.Fatal(err)
	}
	if dead != 1 {
		t.Fatalf("dead = %d", dead)
	}

	replayed, err := infra.ReplayDead(context.Background(), db, table+"_outbox", deadTable, 0, 10)
	if err != nil {
		t.Fatal(err)
	}
	if replayed != 1 {
		t.Fatalf("replayed = %d", replayed)
	}
	metrics, err := infra.Metrics(context.Background(), db, table+"_outbox", deadTable)
	if err != nil {
		t.Fatal(err)
	}
	if metrics.Pending != 1 || metrics.Dead != 0 {
		t.Fatalf("metrics after replay = %+v", metrics)
	}
	success := &recordingPublisher{}
	if published, err := infra.RelayWithTable(context.Background(), db, success, table+"_outbox", 10); err != nil {
		t.Fatal(err)
	} else if published != 1 {
		t.Fatalf("replay published = %d", published)
	}
	if metrics, err := infra.Metrics(context.Background(), db, table+"_outbox", deadTable); err != nil {
		t.Fatal(err)
	} else if metrics.Pending != 0 {
		t.Fatalf("pending after replay = %+v", metrics)
	}

	text, err := infra.OutboxPrometheus(context.Background(), db, table+"_outbox", deadTable)
	if err != nil {
		t.Fatal(err)
	}
	for _, line := range []string{
		"# TYPE liongo_outbox_pending gauge",
		"# TYPE liongo_outbox_dead gauge",
		"liongo_outbox_pending 0",
	} {
		if !strings.Contains(text, line) {
			t.Fatalf("prometheus 缺少 %q:\n%s", line, text)
		}
	}
}
