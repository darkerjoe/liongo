// +----------------------------------------------------------------------
// | darkerjoe [ TheNightGaveMeBlackEyes,ButIUseThemToSearchForLight ]
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Author: darkerjoe <xujoehall@gmail.com> | <gzxuchao@163.com>
// +----------------------------------------------------------------------
// | Description: Package sqlserver registers the SQL Server core.Db driver.
// +----------------------------------------------------------------------

// Package sqlserver registers the SQL Server core.Db driver.
package sqlserver

import (
	"fmt"
	"net/url"
	"strings"

	"github.com/darkerjoe/liongo/v8/core"
	"github.com/darkerjoe/liongo/v8/dbkit"
	"github.com/darkerjoe/liongo/v8/internal/db"
	_ "github.com/microsoft/go-mssqldb"
)

func init() {
	core.RegisterDb("sqlserver", New)
}

type config struct {
	DSN      string
	Hostname string
	Hostport string
	Username string
	Password string
	Database string
	Schema   string
	Encrypt  string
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
		case "encrypt":
			cfg.Encrypt = text
		}
	}
	if cfg.Schema == "" {
		cfg.Schema = "dbo"
	}
	dsn := cfg.DSN
	if dsn == "" {
		if cfg.Username == "" || cfg.Database == "" {
			return nil, fmt.Errorf("db: sqlserver username and database are required (or provide dsn)")
		}
		if cfg.Hostname == "" {
			cfg.Hostname = "127.0.0.1"
		}
		if cfg.Hostport == "" {
			cfg.Hostport = "1433"
		}
		if cfg.Encrypt == "" {
			cfg.Encrypt = "disable"
		}
		u := &url.URL{Scheme: "sqlserver", Host: cfg.Hostname + ":" + cfg.Hostport}
		u.User = url.UserPassword(cfg.Username, cfg.Password)
		q := u.Query()
		q.Set("database", cfg.Database)
		q.Set("encrypt", cfg.Encrypt)
		u.RawQuery = q.Encode()
		dsn = u.String()
	}
	return db.NewSQLWithPool("sqlserver", dsn, cfg.Schema, dbkit.SQLServerDialect{}, dbkit.PoolConfigFromMap(raw))
}
