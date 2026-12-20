// +----------------------------------------------------------------------
// | darkerjoe [ TheNightGaveMeBlackEyes,ButIUseThemToSearchForLight ]
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Author: darkerjoe <xujoehall@gmail.com> | <gzxuchao@163.com>
// +----------------------------------------------------------------------
// | Description: 程序入口：cmd/outbox-replay
// +----------------------------------------------------------------------

package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"regexp"

	liongo "github.com/darkerjoe/liongo/v8"
	"github.com/darkerjoe/liongo/v8/core"
	"github.com/darkerjoe/liongo/v8/internal/ops"
	"github.com/darkerjoe/liongo/v8/internal/x/envx"
)

var identifier = regexp.MustCompile(`^[A-Za-z0-9_]+$`)

func main() {
	var (
		dsn   = flag.String("dsn", "", "MySQL DSN; fallback to LIONGO_MYSQL_DSN / LIONGO_MYSQL_USER")
		table = flag.String("table", "ddd_event_outbox", "outbox table")
		dead  = flag.String("dead", "ddd_event_outbox_dead", "dead letter table")
		id    = flag.Int64("id", 0, "replay one dead event id")
		all   = flag.Bool("all", false, "replay up to -limit dead events")
		limit = flag.Int("limit", 100, "max events to replay")
		yes   = flag.Bool("yes", false, "execute replay")
	)
	flag.Parse()

	if !identifier.MatchString(*table) || !identifier.MatchString(*dead) {
		log.Fatal("table/dead 只允许字母、数字、下划线")
	}
	if *id <= 0 && !*all {
		log.Fatal("需要 -id 或 -all")
	}
	if !*yes {
		fmt.Printf("will replay dead letters from %s into %s; add -yes to execute\n", *dead, *table)
		return
	}

	db, err := openDB(*dsn)
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	count, err := ops.ReplayDead(context.Background(), db, *table, *dead, *id, *limit)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("replayed %d dead events\n", count)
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
