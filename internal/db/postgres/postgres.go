// +----------------------------------------------------------------------
// | darkerjoe [ TheNightGaveMeBlackEyes,ButIUseThemToSearchForLight ]
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Author: darkerjoe <xujoehall@gmail.com> | <gzxuchao@163.com>
// +----------------------------------------------------------------------
// | Description: Package postgres registers the PostgreSQL core.Db driver.
// +----------------------------------------------------------------------

// Package postgres registers the PostgreSQL core.Db driver.
package postgres

import (
	"fmt"
	"net/url"
	"strings"

	"github.com/darkerjoe/liongo/v8/core"
	"github.com/darkerjoe/liongo/v8/dbkit"
	"github.com/darkerjoe/liongo/v8/internal/db"
	_ "github.com/jackc/pgx/v5/stdlib"
)

func init() {
	core.RegisterDb("postgres", New)
}

type config struct {
	DSN      string
	Hostname string
	Hostport string
	Username string
	Password string
	Database string
	Schema   string
	SSLMode  string
}

func New(raw map[string]any) (core.Db, error) {
	var cfg config
	for key, value := range raw {
		text, _ := value.(string)
		switch strings.ToLower(key) {
		case "dsn":
			cfg.DSN = text
		case "hostname", "host":
			cfg.Hostname = text
		case "hostport", "port":
			cfg.Hostport = text
		case "username", "user":
			cfg.Username = text
		case "password":
			cfg.Password = text
		case "database", "dbname":
			cfg.Database = text
		case "schema":
			cfg.Schema = text
		case "sslmode":
			cfg.SSLMode = text
		}
	}
	if cfg.Schema == "" {
		cfg.Schema = "public"
	}
	dsn := cfg.DSN
	if dsn == "" {
		if cfg.Username == "" || cfg.Database == "" {
			return nil, fmt.Errorf("db: postgres username and database are required (or provide dsn)")
		}
		if cfg.Hostname == "" {
			cfg.Hostname = "127.0.0.1"
		}
		if cfg.Hostport == "" {
			cfg.Hostport = "5432"
		}
		if cfg.SSLMode == "" {
			cfg.SSLMode = "disable"
		}
		u := &url.URL{
			Scheme: "postgres",
			Host:   cfg.Hostname + ":" + cfg.Hostport,
			Path:   "/" + cfg.Database,
		}
		u.User = url.UserPassword(cfg.Username, cfg.Password)
		q := u.Query()
		q.Set("sslmode", cfg.SSLMode)
		u.RawQuery = q.Encode()
		dsn = u.String()
	}
	return db.NewSQLWithPool("pgx", dsn, cfg.Schema, dbkit.PostgresDialect{}, dbkit.PoolConfigFromMap(raw))
}
