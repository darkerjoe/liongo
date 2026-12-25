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
	"github.com/darkerjoe/liongo/ddd/projection"
	"github.com/darkerjoe/liongo/internal/x/envx"
)

func main() {
	var (
		dsn             = flag.String("dsn", "", "MySQL DSN; fallback to LIONGO_MYSQL_DSN")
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

	db, err := openDB(*dsn)
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	ctx := context.Background()
	checkpoints, err := projection.NewMySQLCheckpoints(db, *checkpointTable)
	if err != nil {
		log.Fatal(err)
	}
	position, err := checkpoints.Load(ctx, *projectionName)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("projection=%s checkpoint=%d\n", *projectionName, position)

	failures, err := projection.NewMySQLFailures(db, *failureTable)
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

func openDB(flagDSN string) (core.Db, error) {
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
}
