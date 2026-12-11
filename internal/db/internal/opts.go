// +----------------------------------------------------------------------
// | darkerjoe [ TheNightGaveMeBlackEyes,ButIUseThemToSearchForLight ]
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Author: darkerjoe <xujoehall@gmail.com> | <gzxuchao@163.com>
// +----------------------------------------------------------------------
// | Description: 配置文件
// +----------------------------------------------------------------------

package internal

type MysqlOpts struct {
	Type     string   `json:"type"`               // 驱动类型
	DSN      string   `json:"dsn,omitempty"`      // 自定义 DSN, 不为空时将忽略其他参数, 直接使用该值
	Hostname string   `json:"hostname,omitempty"` // 数据库 host
	Database string   `json:"database,omitempty"` // 数据库名称
	Username string   `json:"username,omitempty"` // 数据库用户账号
	Password string   `json:"password,omitempty"` // 数据库用户密码
	Hostport string   `json:"hostport,omitempty"` // 数据库端口
	Prefix   string   `json:"prefix,omitempty"`   // 数据库表前缀
	Parames  []string `json:"parames,omitempty"`  // 扩展参数

	MaxOpenConns           int `json:"max_open_conns,omitempty"`
	MaxIdleConns           int `json:"max_idle_conns,omitempty"`
	ConnMaxLifetimeSeconds int `json:"conn_max_lifetime_seconds,omitempty"`
}
