// +----------------------------------------------------------------------
// | darkerjoe [ TheNightGaveMeBlackEyes,ButIUseThemToSearchForLight ]
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Author: darkerjoe <xujoehall@gmail.com> | <gzxuchao@163.com>
// +----------------------------------------------------------------------
// | Description: Projection checkpoint/failure administration CLI
// +----------------------------------------------------------------------
package main

import (
	"context"
	"flag"
	"fmt"
	"log"

	liongo "github.com/darkerjoe/liongo"
	"github.com/darkerjoe/liongo/core"
	"github.com/darkerjoe/liongo/ddd/infrastructure/projection"
	"github.com/darkerjoe/liongo/internal/db/postgres"
	"github.com/darkerjoe/liongo/internal/db/sqlite"
	"github.com/darkerjoe/liongo/internal/db/sqlserver"
	"github.com/darkerjoe/liongo/internal/x/envx"
)

func main() {
	var (
		driver          = flag.String("driver", "mysql", "event store driver: mysql, postgres, sqlite or sqlserver")
		dsn             = flag.String("dsn", "", "database DSN; fallback to the matching LIONGO_*_DSN")
		projectionName  = flag.String("projection", "", "projection name")
		checkpointTable = flag.String("checkpoint-table", "ddd_projection_checkpoints", "checkpoint table")
		failureTable    = flag.String("failure-table", "ddd_projection_failures", "failure table")
		reset           = flag.Bool("reset", false, "reset projection checkpoint to 0")
		replayFailure   = flag.Bool("replay-failure", false, "rewind checkpoint to the first recorded failure")
		listFailures    = flag.Bool("list-failures", false, "list recorded failures")
		clearFailures   = flag.Bool("clear-failures", false, "clear recorded failures")
		yes             = flag.Bool("yes", false, "confirm reset/replay/clear")
	)
	flag.Parse()

	if *projectionName == "" {
		log.Fatal("-projection is required")
	}
	if *reset && *replayFailure {
		log.Fatal("-reset and -replay-failure are mutually exclusive")
	}
	if *reset || *replayFailure || *clearFailures {
		if !*yes {
			log.Fatal("reset/replay/clear requires -yes")
		}
	}

	db, err := openDB(*driver, *dsn)
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	ctx := context.Background()
	var checkpoints projection.CheckpointStore
	switch *driver {
	case "mysql":
		checkpoints, err = projection.NewMySQLCheckpoints(db, *checkpointTable)
	case "postgres":
		checkpoints, err = projection.NewPostgresCheckpoints(db, *checkpointTable)
	case "sqlite":
		checkpoints, err = projection.NewSQLiteCheckpoints(db, *checkpointTable)
	case "sqlserver":
		checkpoints, err = projection.NewSQLServerCheckpoints(db, *checkpointTable)
	default:
		log.Fatalf("unsupported driver %q", *driver)
	}
	if err != nil {
		log.Fatal(err)
	}
	position, err := checkpoints.Load(ctx, *projectionName)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("projection=%s checkpoint=%d\n", *projectionName, position)

	var failures projection.FailureStore
	switch *driver {
	case "mysql":
		failures, err = projection.NewMySQLFailures(db, *failureTable)
	case "postgres":
		failures, err = projection.NewPostgresFailures(db, *failureTable)
	case "sqlite":
		failures, err = projection.NewSQLiteFailures(db, *failureTable)
	case "sqlserver":
		failures, err = projection.NewSQLServerFailures(db, *failureTable)
	}
	if err != nil {
		log.Fatal(err)
	}
	if *reset {
		if err := checkpoints.Reset(ctx, *projectionName); err != nil {
			log.Fatal(err)
		}
		fmt.Printf("checkpoint reset: projection=%s\n", *projectionName)
	}
	if *replayFailure {
		position, err := projection.ReplayFailure(ctx, checkpoints, failures, *projectionName)
		if err != nil {
			log.Fatal(err)
		}
		fmt.Printf("checkpoint rewound before failure: projection=%s position=%d\n", *projectionName, position)
	}
	if *clearFailures || *listFailures {
		items, err := failures.List(ctx, *projectionName, 1000)
		if err != nil {
			log.Fatal(err)
		}
		if *listFailures {
			for _, item := range items {
				fmt.Printf("failure position=%d event_id=%s attempts=%d error=%s\n", item.Position, item.EventID, item.Attempts, item.Error)
			}
			fmt.Printf("failures=%d\n", len(items))
		}
		if *clearFailures {
			for _, item := range items {
				if err := failures.Clear(ctx, *projectionName, item.Position); err != nil {
					log.Fatal(err)
				}
			}
			fmt.Printf("failures cleared=%d\n", len(items))
		}
	}
	fmt.Println("restart the application projector to replay from the checkpoint")
}

func openDB(driver, flagDSN string) (core.Db, error) {
	switch driver {
	case "postgres":
		dsn := flagDSN
		if dsn == "" {
			dsn = envx.String("LIONGO_POSTGRES_DSN", "")
		}
		if dsn == "" {
			return nil, fmt.Errorf("set -dsn or LIONGO_POSTGRES_DSN for postgres")
		}
		return postgres.New(map[string]any{"dsn": dsn, "schema": "public"})
	case "sqlite":
		dsn := flagDSN
		if dsn == "" {
			dsn = envx.String("LIONGO_SQLITE_DSN", "")
		}
		if dsn == "" {
			return nil, fmt.Errorf("set -dsn or LIONGO_SQLITE_DSN for sqlite")
		}
		return sqlite.New(map[string]any{"dsn": dsn})
	case "sqlserver":
		dsn := flagDSN
		if dsn == "" {
			dsn = envx.String("LIONGO_SQLSERVER_DSN", "")
		}
		if dsn == "" {
			return nil, fmt.Errorf("set -dsn or LIONGO_SQLSERVER_DSN for sqlserver")
		}
		return sqlserver.New(map[string]any{"dsn": dsn, "schema": "dbo"})
	case "mysql":
		dsn := flagDSN
		if dsn == "" {
			dsn = envx.String("LIONGO_MYSQL_DSN", "")
		}
		if dsn == "" {
			user, ok := envx.Lookup("LIONGO_MYSQL_USER")
			if !ok || user == "" {
				return nil, fmt.Errorf("set -dsn, LIONGO_MYSQL_DSN or LIONGO_MYSQL_USER")
			}
			dsn = fmt.Sprintf("%s:%s@tcp(%s:%s)/%s?charset=utf8mb4&parseTime=true&loc=Local",
				user,
				envx.String("LIONGO_MYSQL_PASSWORD", ""),
				envx.String("LIONGO_MYSQL_HOST", "127.0.0.1"),
				envx.String("LIONGO_MYSQL_PORT", "3306"),
				envx.String("LIONGO_MYSQL_DATABASE", "godevelop"),
			)
		}
		return liongo.NewMysqlWithConf(&liongo.MysqlOpts{Type: "mysql", DSN: dsn})
	default:
		return nil, fmt.Errorf("unsupported driver %q", driver)
	}
}
