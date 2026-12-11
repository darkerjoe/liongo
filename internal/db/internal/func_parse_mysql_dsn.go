// +----------------------------------------------------------------------
// | darkerjoe [ TheNightGaveMeBlackEyes,ButIUseThemToSearchForLight ]
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Author: darkerjoe <xujoehall@gmail.com> | <gzxuchao@163.com>
// +----------------------------------------------------------------------
// | Description: ParseMysqlDSN 解析 MySQL DSN
// +----------------------------------------------------------------------

package internal

import (
	"fmt"
	"net"
	"regexp"
	"strings"
)

// ParseMysqlDSN 从 DSN 中提取用户名、密码、主机、端口、数据库名、连接参数
// 支持格式：
//   - user:pass@tcp(127.0.0.1:3306)/db?charset=utf8
//   - user@tcp(127.0.0.1:3306)/db
//   - tcp(127.0.0.1:3306)/db?timeout=5s
//   - /db?parseTime=true  （无用户和主机）
//   - user:pass@/db        （无主机，使用默认socket）
func ParseMysqlDSN(dsn string) (user, password, host, port, dbname string, params map[string]string, err error) {
	// 正则分组解释：
	//   user   - 用户名（不含 : 和 @）
	//   pass   - 密码（不含 @，可能为空）
	//   proto  - 协议名（tcp/unix 等）
	//   addr   - 括号内的地址（如 127.0.0.1:3306 或 /path/socket）
	//   host   - 无括号时的直接主机（如 localhost）
	//   db     - 数据库名（不含 ?）
	//   params - 查询字符串（多个参数用 & 分隔）
	re := regexp.MustCompile(`^(?:(?P<user>[^:@]+)(?::(?P<pass>[^@]*))?@)?(?:(?P<proto>\w+)\((?P<addr>[^)]+)\)|(?P<host>[^/]+))?/(?P<db>[^?]+)(?:\?(?P<params>.*))?$`)
	matches := re.FindStringSubmatch(dsn)
	if matches == nil {
		return "", "", "", "", "", nil, fmt.Errorf("invalid DSN format: %s", dsn)
	}

	// 提取命名分组的值
	groupNames := re.SubexpNames()
	for i, name := range groupNames {
		if i == 0 { // 整体匹配
			continue
		}
		val := matches[i]
		switch name {
		case "user":
			user = val
		case "pass":
			password = val
		case "addr":
			host = val // 优先使用括号内地址（如 tcp(127.0.0.1) 中的 127.0.0.1）
		case "host":
			if host == "" { // 如果没有 addr 分组，则用 plain host
				host = val
			}
		case "db":
			dbname = val
		case "params":
			params = parseParams(val)
		}
	}

	// 分离 host 和 port（如果存在）
	if host != "" {
		if h, p, e := net.SplitHostPort(host); e == nil {
			host = h
			port = p
		}
	}

	return
}

// parseParams 解析查询字符串为 map[string]string
func parseParams(raw string) map[string]string {
	m := make(map[string]string)
	if raw == "" {
		return m
	}
	// for _, pair := range strings.Split(raw, "&") {
	for pair := range strings.SplitSeq(raw, "&") {
		if pair == "" {
			continue
		}
		parts := strings.SplitN(pair, "=", 2)
		key := parts[0]
		val := ""
		if len(parts) > 1 {
			val = parts[1] // 注意：值可能经过 URL 编码，如果需要解码可调用 url.QueryUnescape(val)
		}
		m[key] = val
	}
	return m
}
