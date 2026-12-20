// +----------------------------------------------------------------------
// | darkerjoe [ TheNightGaveMeBlackEyes,ButIUseThemToSearchForLight ]
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Author: darkerjoe <xujoehall@gmail.com> | <gzxuchao@163.com>
// +----------------------------------------------------------------------
// | Description: 程序入口：cmd/task-rebuild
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
	"github.com/darkerjoe/liongo/v8/internal/x/envx"
)

var identifier = regexp.MustCompile(`^[A-Za-z0-9_]+$`)

func main() {
	var (
		dsn   = flag.String("dsn", "", "MySQL DSN; fallback to LIONGO_MYSQL_DSN / LIONGO_MYSQL_USER")
		table = flag.String("table", "ddd_tasks", "write model table")
		view  = flag.String("view", "ddd_task_views", "read model table")
		yes   = flag.Bool("yes", false, "execute rebuild")
	)
	flag.Parse()

	if !identifier.MatchString(*table) || !identifier.MatchString(*view) {
		log.Fatal("table/view 只允许字母、数字、下划线")
	}
	if !*yes {
		fmt.Printf("will rebuild %s from %s; add -yes to execute\n", *view, *table)
		return
	}

	db, err := openDB(*dsn)
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	ctx := context.Background()
	err = db.Transaction(func(tx core.Db) error {
		if _, err := tx.DB().ExecContext(ctx, "DELETE FROM "+*view); err != nil {
			return err
		}
		_, err := tx.DB().ExecContext(ctx, fmt.Sprintf(`INSERT INTO %s
			(id, title, status, created_at, updated_at, version)
			SELECT id, title, status, created_at, updated_at, version
			FROM %s WHERE deleted_at IS NULL`, *view, *table))
		return err
	})
	if err != nil {
		log.Fatal(err)
	}

	var total int
	if err := db.DB().QueryRow("SELECT COUNT(*) FROM " + *view).Scan(&total); err != nil {
		log.Fatal(err)
	}
	fmt.Printf("rebuilt %s: %d rows\n", *view, total)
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
