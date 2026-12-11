// +----------------------------------------------------------------------
// | darkerjoe [ TheNightGaveMeBlackEyes,ButIUseThemToSearchForLight ]
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Author: darkerjoe <xujoehall@gmail.com> | <gzxuchao@163.com>
// +----------------------------------------------------------------------
// | Description: 配置模板生成
// +----------------------------------------------------------------------

package config

import (
	"fmt"
	"os"
	"path/filepath"
)

type templateFile struct {
	name string
	body string
}

var defaultTemplates = []templateFile{
	{name: "app.json", body: `{
  "server": {
    "addr": ":8080",
    "max_body_size": 20971520,
    "read_timeout": "5s",
    "write_timeout": "10s",
    "idle_timeout": "60s",
    "shutdown_timeout": "10s"
  },
  "components": {
    "response": "text",
    "router": "v0.0.1",
    "logger": "default",
    "lang": "default",
    "db": "default",
    "cache": "default",
    "session": "default",
    "validate": "default",
    "filesystem": "default"
  }
}
`},
	{name: "routes.json", body: `{
  "routes": [
    {
      "id": "home",
      "method": "GET",
      "path": "/",
      "handler": "home"
    }
  ]
}
`},
	{name: "db.json", body: `{
  "default": {
    "driver": "mysql",
    "hostname": "127.0.0.1",
    "hostport": "3306",
    "database": "liongo",
    "username": "liongo_app",
    "password": "${DB_PASSWORD}",
    "prefix": "lg_",
    "parames": ["charset", "utf8mb4", "parseTime", "true", "loc", "Local"]
  }
}
`},
	{name: "logger.json", body: `{
  "default": {
    "driver": "file",
    "level": "INFO",
    "content_type": "json",
    "path": "./logs",
    "ext": ".log",
    "file_size": 1024,
    "max_files": 30
  }
}
`},
	{name: "cache.json", body: `{
  "default": {
    "driver": "smap",
    "max_items": 10000
  }
}
`},
	{name: "session.json", body: `{
  "default": {
    "driver": "memory",
    "secret": "${SESSION_SECRET}"
  }
}
`},
	{name: "validate.json", body: `{
  "default": {
    "driver": "default",
    "locale": "en",
    "lang": "default"
  }
}
`},
	{name: "filesystem.json", body: `{
  "default": {
    "driver": "local",
    "root": "./storage",
    "base_url": "/storage",
    "public": true,
    "perm": "0755",
    "max_upload_size": 10485760,
    "follow_symlinks": false,
    "upload": {
      "dir": "uploads",
      "max_size": 10485760,
      "naming": "{date:2006/01/02}/{uuid}{ext}",
      "allowed_ext": [],
      "allowed_mime": [],
      "overwrite": false,
      "preserve_original": true,
      "timezone": "Local"
    },
    "chunked": {
      "enabled": true,
      "temp_dir": ".uploads",
      "chunk_size": 5242880,
      "max_chunks": 10000,
      "max_total_size": 5368709120,
      "session_ttl": "24h",
      "checksum": "sha256"
    }
  }
}
`},
	{name: "lang.json", body: `{
  "default": {
    "driver": "texter"
  }
}
`},
	{name: ".env.example", body: `DB_PASSWORD=change-me
SESSION_SECRET=change-me-too
`},
}

// WriteTemplates 将默认配置模板写入 dir；已存在的文件默认不覆盖。
func WriteTemplates(dir string, force bool) error {
	if dir == "" {
		dir = "configs"
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return fmt.Errorf("config: create %q: %w", dir, err)
	}
	for _, tmpl := range defaultTemplates {
		path := filepath.Join(dir, tmpl.name)
		if !force {
			if _, err := os.Stat(path); err == nil {
				return fmt.Errorf("config: %q already exists (use -force to overwrite)", path)
			} else if !os.IsNotExist(err) {
				return fmt.Errorf("config: stat %q: %w", path, err)
			}
		}
		if err := os.WriteFile(path, []byte(tmpl.body), 0o644); err != nil {
			return fmt.Errorf("config: write %q: %w", path, err)
		}
	}
	return nil
}
