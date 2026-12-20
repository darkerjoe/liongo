// +----------------------------------------------------------------------
// | darkerjoe [ TheNightGaveMeBlackEyes,ButIUseThemToSearchForLight ]
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Author: darkerjoe <xujoehall@gmail.com> | <gzxuchao@163.com>
// +----------------------------------------------------------------------
// | Description: 程序入口：cmd/migrate
// +----------------------------------------------------------------------

package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"log"
	"os"
	"strings"
	"text/tabwriter"
	"time"

	liongo "github.com/darkerjoe/liongo/v8"
	"github.com/darkerjoe/liongo/v8/core"
	"github.com/darkerjoe/liongo/v8/internal/x/envx"
	"github.com/darkerjoe/liongo/v8/orm/migrate"
)

func main() {
	var (
		dsn      = flag.String("dsn", "", "MySQL DSN; fallback to LIONGO_MYSQL_DSN / LIONGO_MYSQL_USER")
		dir      = flag.String("dir", "ops/migrations", "migration SQL directory")
		table    = flag.String("table", "schema_migrations", "version table")
		steps    = flag.Int("steps", 1, "rollback steps for down")
		lockWait = flag.Duration("lock-timeout", 10*time.Second, "migration lock timeout")
		asJSON   = flag.Bool("json", false, "print status as JSON")
	)
	flag.Parse()
	// 兼容旧目录：一个版本内允许未显式指定 -dir 时回退。
	if *dir == "ops/migrations" {
		if _, err := os.Stat(*dir); os.IsNotExist(err) {
			if _, legacyErr := os.Stat("migrations"); legacyErr == nil {
				*dir = "migrations"
				log.Printf("migration dir: fallback to legacy %q", *dir)
			}
		}
	}

	command := "status"
	raw := os.Args[1:]
	// 支持 "migrate status -flags" 与 "migrate -flags status" 两种写法
	if len(raw) > 0 && !strings.HasPrefix(raw[0], "-") {
		command = strings.ToLower(raw[0])
		if err := flag.CommandLine.Parse(raw[1:]); err != nil {
			log.Fatal(err)
		}
	}
	if flag.NArg() > 0 {
		command = strings.ToLower(flag.Arg(0))
	}
	if command != "up" && command != "down" && command != "status" {
		fmt.Fprintf(os.Stderr, "usage: migrate [status|up|down] [flags]\n")
		os.Exit(2)
	}

	db, err := openDB(*dsn)
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	runner, err := migrate.NewWithOptions(db, migrate.Options{
		Table:       *table,
		LockTimeout: *lockWait,
	})
	if err != nil {
		log.Fatal(err)
	}
	if _, err := os.Stat(*dir); err == nil {
		if err := runner.AddFS(os.DirFS(*dir), "."); err != nil {
			log.Fatal(err)
		}
	} else if command != "status" {
		log.Fatalf("migration dir %q not found", *dir)
	}

	ctx := context.Background()
	switch command {
	case "up":
		applied, err := runner.Up(ctx)
		if err != nil {
			log.Fatal(err)
		}
		fmt.Println("applied:", formatList(applied))
	case "down":
		reverted, err := runner.Down(ctx, *steps)
		if err != nil {
			log.Fatal(err)
		}
		fmt.Println("reverted:", formatList(reverted))
	case "status":
		statuses, err := runner.Status(ctx)
		if err != nil {
			log.Fatal(err)
		}
		if *asJSON {
			payload, err := json.MarshalIndent(statuses, "", "  ")
			if err != nil {
				log.Fatal(err)
			}
			fmt.Println(string(payload))
			return
		}
		printStatus(statuses)
	}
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

func printStatus(statuses []migrate.Status) {
	writer := tabwriter.NewWriter(os.Stdout, 0, 4, 2, ' ', 0)
	fmt.Fprintln(writer, "ID\tNAME\tAPPLIED\tCHECKSUM\tAPPLIED_AT")
	for _, item := range statuses {
		applied := "no"
		checksum := "-"
		appliedAt := "-"
		if item.Applied {
			applied = "yes"
			if item.ChecksumOK {
				checksum = "ok"
			} else {
				checksum = "MISMATCH"
			}
			if !item.AppliedAt.IsZero() {
				appliedAt = item.AppliedAt.Format("2006-01-02 15:04:05")
			}
		}
		fmt.Fprintf(writer, "%s\t%s\t%s\t%s\t%s\n", item.ID, item.Name, applied, checksum, appliedAt)
	}
	_ = writer.Flush()
}

func formatList(items []string) string {
	if len(items) == 0 {
		return "(none)"
	}
	return strings.Join(items, ", ")
}
