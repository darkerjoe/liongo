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
package logger

import "context"

// Opts 配置接口
type opts interface {
	// GetLevel 返回日志记录级别, 如 "debug"
	GetLevel() string
	// GetSource 返回是否在日志内容中加入资源跟踪信息
	GetIsSource() bool
	// GetContentType 返回日志内容格式, 如 "json"
	GetContentType() string
	// GetFlushInterval 返回定时刷新间隔
	GetFlushInterval() int
	// GetIsRealtimeWrite 返回是否实时写入
	GetInstant() bool
	// GetCtx 返回 context.Context 对象
	GetCtx() context.Context
	// GetMaxBatch 返回缓冲条数阈值(字节), 0 表示不按阈值刷新
	GetMaxBatch() int
	// GetSampleRate 返回采样率(0-100), 0 表示不采样
	GetSampleRate() int
}

// 公共配置项
type commonOpts struct {
	Level       string `json:"level"`          // 日志记录级别, 如 "debug"
	Source      bool   `json:"source"`         // 是否在日志内容中加入资源跟踪信息
	ContentType string `json:"content_type"`   // 日志内容格式, 支持 text/json... 格式
	Interval    int    `json:"interval"`       // 定时刷新间隔
	Instant     bool   `json:"realtime_write"` // 是否实时写入, file driver
	MaxBatch    int    `json:"max_batch"`      // 缓冲达到该字节数立即刷新
	SampleRate  int    `json:"sample_rate"`    // 采样率(0-100), 0 表示不采样
	Ctx         context.Context
}

// 实现接口方法
func (co *commonOpts) GetLevel() string        { return co.Level }
func (co *commonOpts) GetIsSource() bool       { return co.Source }
func (co *commonOpts) GetContentType() string  { return co.ContentType }
func (co *commonOpts) GetFlushInterval() int   { return co.Interval }
func (co *commonOpts) GetInstant() bool        { return co.Instant }
func (co *commonOpts) GetCtx() context.Context { return co.Ctx }
func (co *commonOpts) GetMaxBatch() int        { return co.MaxBatch }
func (co *commonOpts) GetSampleRate() int      { return co.SampleRate }

// 文件驱动配置项
type fileOpts struct {
	commonOpts
	LogPath string `json:"path"`      // 日志保存目录, file driver
	FileExt string `json:"ext"`       // 日志文件后缀, file driver
	MaxFile int    `json:"max_files"` // 单个目录最大日志文件数量, file driver
	MaxSize int    `json:"file_size"` // 单个日志文件大小限制(单位 MB) file driver
}

// 默认文件驱动配置
// 键名必须与 fileOpts 的 json tag 完全一致, 否则默认值不会生效
var defaultFileOpts = map[string]any{
	"level":          "INFO",               // 允许记录的日志级别
	"source":         false,                // 是否在日志内容中加入资源跟踪信息
	"content_type":   "json",               // 日志内容格式, 支持 text/json... 格式
	"interval":       500,                  // 定时刷新间隔(毫秒)
	"realtime_write": false,                // 是否实时写入
	"max_batch":      0,                    // 缓冲字节阈值, 0 表示不启用
	"sample_rate":    0,                    // 采样率(0-100), 0 表示不采样
	"path":           "./logs",             // 日志保存目录
	"ext":            ".log",               // 日志文件后缀
	"max_files":      1000,                 // 单个目录最大日志文件数量
	"file_size":      1024,                 // 单个日志文件大小限制(单位 MB)
	"context":        context.Background(), // 上下文对象
}

// func bdefaultFileOpts() *fileOpts {
// 	var cfg fileOpts
// 	cfg.Level         = "debug"
// 	cfg.Source        = true
// 	cfg.ContentType   = "json"
// 	cfg.Interval      = 500
// 	cfg.Instant       = false
// 	cfg.LogPath       = "/"
// 	cfg.FileExt       = ".log"
// 	cfg.MaxFile       = 1000
// 	cfg.MaxSize       = 1024  // 1G
// 	cfg.Ctx           = context.Background()

//		return &cfg
//	}
//
// 邮件驱动配置项
type emailOpts struct {
	commonOpts
	Host string   `json:"host"`   // smtp host, email driver
	Port string   `json:"port"`   // smtp port, email driver
	Pass string   `json:"passwd"` // smtp password, email driver
	From string   `json:"from"`   // 发件人, also smtp account, email driver
	To   []string `json:"to"`     // 收件人, 支持多个, email driver
}

// 默认邮件驱动配置
// 键名必须与 emailOpts 的 json tag 完全一致, 否则默认值不会生效
var defaultEmailOpts = map[string]any{
	"level":          "error",              // 允许记录的日志级别
	"source":         false,                // 是否在日志内容中加入资源跟踪信息
	"content_type":   "json",               // 日志内容格式, 支持 text/json... 格式
	"interval":       500,                  // 定时刷新间隔(毫秒)
	"realtime_write": false,                // 是否实时写入
	"max_batch":      0,                    // 缓冲字节阈值, 0 表示不启用
	"sample_rate":    0,                    // 采样率(0-100), 0 表示不采样
	"context":        context.Background(), // 上下文对象
	"host":           "",                   // 邮件主机
	"port":           "",                   // 端口
	"passwd":         "",                   // 密码
	"from":           "",                   // 发件人(也是登录账号)
	"to":             []string{},           // 收件人列表
}

// func defaultEmailOpts() *emailOpts {
// 	var cfg emailOpts
// 	cfg.Level         = "debug"
// 	cfg.Source        = true
// 	cfg.ContentType   = "json"
// 	cfg.Interval      = 500
// 	cfg.Instant       = false
// 	cfg.Ctx           = context.Background()

// 	return &cfg
// }
