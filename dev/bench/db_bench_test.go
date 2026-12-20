// +----------------------------------------------------------------------
// | darkerjoe [ TheNightGaveMeBlackEyes,ButIUseThemToSearchForLight ]
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Author: darkerjoe <xujoehall@gmail.com> | <gzxuchao@163.com>
// +----------------------------------------------------------------------
// | Description: 单元测试：db_bench_test.go
// +----------------------------------------------------------------------

package bench

import (
	"os"
	"path/filepath"
	"testing"

	liongo "github.com/darkerjoe/liongo/v8"
	"github.com/darkerjoe/liongo/v8/core"
)

type target struct {
	name string
	open func(tb testing.TB) core.Db
	ddl  string
}

func targets() []target {
	return []target{
		{
			name: "mysql",
			open: func(tb testing.TB) core.Db {
				dsn := os.Getenv("LIONGO_MYSQL_DSN")
				if dsn == "" {
					tb.Skip("LIONGO_MYSQL_DSN is not set")
				}
				db, err := liongo.NewMysqlWithConf(&liongo.MysqlOpts{Type: "mysql", DSN: dsn})
				if err != nil {
					tb.Fatal(err)
				}
				return db
			},
			ddl: `CREATE TABLE bench_tasks (
				id BIGINT NOT NULL AUTO_INCREMENT,
				tenant_id VARCHAR(64) NOT NULL DEFAULT '',
				title VARCHAR(128) NOT NULL DEFAULT '',
				status VARCHAR(32) NOT NULL DEFAULT '',
				created_at DATETIME NULL,
				PRIMARY KEY (id)
			) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4`,
		},
		{
			name: "postgres",
			open: func(tb testing.TB) core.Db {
				dsn := os.Getenv("LIONGO_POSTGRES_DSN")
				if dsn == "" {
					tb.Skip("LIONGO_POSTGRES_DSN is not set")
				}
				db, err := liongo.NewDb("postgres", map[string]any{"dsn": dsn, "schema": "public"})
				if err != nil {
					tb.Fatal(err)
				}
				return db
			},
			ddl: `CREATE TABLE bench_tasks (
				id BIGSERIAL PRIMARY KEY,
				tenant_id VARCHAR(64) NOT NULL DEFAULT '',
				title VARCHAR(128) NOT NULL DEFAULT '',
				status VARCHAR(32) NOT NULL DEFAULT '',
				created_at TIMESTAMPTZ NULL
			)`,
		},
		{
			name: "sqlite",
			open: func(tb testing.TB) core.Db {
				path := filepath.Join(tb.TempDir(), "bench.db")
				db, err := liongo.NewDb("sqlite", map[string]any{"dsn": path})
				if err != nil {
					tb.Fatal(err)
				}
				return db
			},
			ddl: `CREATE TABLE bench_tasks (
				id INTEGER PRIMARY KEY AUTOINCREMENT,
				tenant_id TEXT NOT NULL DEFAULT '',
				title TEXT NOT NULL DEFAULT '',
				status TEXT NOT NULL DEFAULT '',
				created_at DATETIME NULL
			)`,
		},
		{
			name: "sqlserver",
			open: func(tb testing.TB) core.Db {
				dsn := os.Getenv("LIONGO_SQLSERVER_DSN")
				if dsn == "" {
					tb.Skip("LIONGO_SQLSERVER_DSN is not set")
				}
				db, err := liongo.NewDb("sqlserver", map[string]any{"dsn": dsn, "schema": "dbo"})
				if err != nil {
					tb.Fatal(err)
				}
				return db
			},
			ddl: `CREATE TABLE bench_tasks (
				id BIGINT IDENTITY(1,1) PRIMARY KEY,
				tenant_id VARCHAR(64) NOT NULL DEFAULT '',
				title VARCHAR(128) NOT NULL DEFAULT '',
				status VARCHAR(32) NOT NULL DEFAULT '',
				created_at DATETIME2 NULL
			)`,
		},
	}
}

func BenchmarkDatabase(b *testing.B) {
	for _, target := range targets() {
		b.Run(target.name, func(b *testing.B) {
			db := target.open(b)
			defer db.Close()
			_, _ = db.DB().Exec("DROP TABLE IF EXISTS bench_tasks")
			if _, err := db.DB().Exec(target.ddl); err != nil {
				b.Fatal(err)
			}
			defer db.DB().Exec("DROP TABLE IF EXISTS bench_tasks")

			b.Run("insert", func(b *testing.B) {
				for i := 0; i < b.N; i++ {
					if _, err := db.Table("bench_tasks").Insert(map[string]any{
						"tenant_id": "t1", "title": "bench", "status": "todo",
					}); err != nil {
						b.Fatal(err)
					}
				}
			})

			result, err := db.Table("bench_tasks").Insert(map[string]any{
				"tenant_id": "t1", "title": "lookup", "status": "todo",
			})
			if err != nil {
				b.Fatal(err)
			}
			id, err := result.LastInsertId()
			if err != nil {
				b.Fatal(err)
			}

			b.Run("find", func(b *testing.B) {
				for i := 0; i < b.N; i++ {
					row, err := db.Table("bench_tasks").Field("id,title").Where(map[string]any{"id": id}).Find()
					if err != nil {
						b.Fatal(err)
					}
					var gotID int64
					var title string
					if err := row.Scan(&gotID, &title); err != nil {
						b.Fatal(err)
					}
				}
			})

			b.Run("select_page", func(b *testing.B) {
				for i := 0; i < b.N; i++ {
					rows, err := db.Table("bench_tasks").Field("id,title").Order(map[string]string{"id": "ASC"}, false).Limit(100).Select()
					if err != nil {
						b.Fatal(err)
					}
					rows.Close()
				}
			})

			b.Run("insert_batch_100", func(b *testing.B) {
				rows := make([]map[string]any, 100)
				for i := range rows {
					rows[i] = map[string]any{"tenant_id": "t1", "title": "batch", "status": "todo"}
				}
				for i := 0; i < b.N; i++ {
					if _, err := db.Table("bench_tasks").Inserts(rows); err != nil {
						b.Fatal(err)
					}
				}
			})

			b.Run("parallel_find", func(b *testing.B) {
				b.RunParallel(func(pb *testing.PB) {
					local := db
					if cloner, ok := db.(interface{ Clone() core.Db }); ok {
						local = cloner.Clone()
					}
					for pb.Next() {
						row, err := local.Table("bench_tasks").Field("id,title").Where(map[string]any{"id": id}).Find()
						if err != nil {
							b.Fatal(err)
						}
						var gotID int64
						var title string
						if err := row.Scan(&gotID, &title); err != nil {
							b.Fatal(err)
						}
					}
				})
			})

			b.Run("count", func(b *testing.B) {
				for i := 0; i < b.N; i++ {
					if _, err := db.Table("bench_tasks").Count(); err != nil {
						b.Fatal(err)
					}
				}
			})

			b.Run("transaction", func(b *testing.B) {
				for i := 0; i < b.N; i++ {
					if err := db.Transaction(func(tx core.Db) error {
						_, err := tx.Table("bench_tasks").Insert(map[string]any{
							"tenant_id": "t1", "title": "tx", "status": "todo",
						})
						return err
					}); err != nil {
						b.Fatal(err)
					}
				}
			})
		})
	}
}
