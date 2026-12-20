// +----------------------------------------------------------------------
// | darkerjoe [ TheNightGaveMeBlackEyes,ButIUseThemToSearchForLight ]
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Author: darkerjoe <xujoehall@gmail.com> | <gzxuchao@163.com>
// +----------------------------------------------------------------------
// | Description: 程序入口：cmd/consumer-gc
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
		table = flag.String("table", "ddd_consumer_events", "consumer idempotency table")
		days  = flag.Int("days", 30, "retain processed/stale rows for N days")
		yes   = flag.Bool("yes", false, "execute cleanup")
	)
	flag.Parse()

	if !identifier.MatchString(*table) {
		log.Fatal("table 只允许字母、数字、下划线")
	}
	if !*yes {
		fmt.Printf("will delete consumer events older than %d days from %s; add -yes to execute\n", *days, *table)
		return
	}

	db, err := openDB(*dsn)
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	count, err := ops.PurgeConsumerEvents(context.Background(), db, *table, *days)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("deleted %d consumer events\n", count)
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
