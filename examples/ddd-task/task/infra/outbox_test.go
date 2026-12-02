package infra_test

import (
	"context"
	"testing"

	liongo "github.com/darkerjoe/liongo"
	"github.com/darkerjoe/liongo/ddd/event"
	dddmodel "github.com/darkerjoe/liongo/ddd/model"
	"github.com/darkerjoe/liongo/examples/ddd-task/task/domain"
	"github.com/darkerjoe/liongo/examples/ddd-task/task/infra"
	"github.com/darkerjoe/liongo/internal/x/envx"
)

type recordingPublisher struct {
	events []event.Event
}

func (p *recordingPublisher) Publish(entity dddmodel.Entity) []error {
	p.events = append(p.events, entity.GetEvents()...)
	return nil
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
	for _, name := range []string{table, table + "_views", table + "_outbox"} {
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
		last_error TEXT NULL, PRIMARY KEY (id)
	) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4`); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		for _, name := range []string{table, table + "_views", table + "_outbox"} {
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
}
