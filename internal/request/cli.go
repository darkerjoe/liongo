// +----------------------------------------------------------------------
// | darkerjoe [ TheNightGaveMeBlackEyes,ButIUseThemToSearchForLight ]
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Author: darkerjoe <xujoehall@gmail.com> | <gzxuchao@163.com>
// +----------------------------------------------------------------------
// | Description: cli 请求组件Cli模式类
// +----------------------------------------------------------------------
package request

import (
	"flag"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/darkerjoe/liongo/v8/internal/x/netx"
)

type cli struct {
	base
}

// NewCli 创建 CLI 请求；参数/URL 错误返回 error，不退出进程。
func NewCli() (*cli, error) {
	ins := &cli{}
	if err := ins.commandLine(); err != nil {
		return nil, err
	}
	request, err := ins.buildHttpRequest()
	if err != nil {
		return nil, err
	}
	ins.initialize(request, ins.buildHttpResponse())
	ins.InitCookies()
	return ins, nil
}

// 接收命令行参数
type CliVar struct {
	vsh      VirtuallySetHeader
	vah      VirtuallyAddHeader
	vc       VirtuallyCookie
	help     bool // 打印帮助信息
	url      string
	realIp   string // 模拟客户端真实IP地址, 默认: 127.0.0.1
	protocol string
	method   string
	reqBody  string // 请求体body
}

var cliVar = &CliVar{}

// commandLine 创建命令行: 非HTTP访问类型独有
func (c *cli) commandLine() error {
	var fs = flag.NewFlagSet("vhttp", flag.ContinueOnError)
	fs.SetOutput(os.Stderr)
	fs.StringVar(&cliVar.url, "url", "", "完整URL, 将用于创建 *http.Request 对象")
	fs.StringVar(&cliVar.realIp, "realip", "127.0.0.1", "模拟客户端真实IP地址")
	fs.StringVar(&cliVar.protocol, "proto", "HTTP/1.0", "模拟请求页面时通信协议的名称和版本")
	fs.StringVar(&cliVar.method, "method", "GET", "模拟当前请求类型")
	fs.StringVar(&cliVar.reqBody, "body", "", `模拟请求体数据, 传参格式为: -body="{name:"name", age:18}"`)

	fs.Var(&cliVar.vsh, "vsheader", `模拟指定的 http.Header 参数, 传参格式为: -vsheader="key1:value;key2:value"`)
	fs.Var(&cliVar.vah, "vaheader", `模拟自定义 http.Header 参数, 传参格式为: -vaheader="key1:value;key2:value"`)
	fs.Var(&cliVar.vc, "vcookie", `模拟 http.Cookie 参数, 传参格式为: -vcookie="ml[value:"zh-CN",maxAge:0]", 多个值以 "," 号分隔`)
	// 定义帮助
	fs.Usage = func() {
		fmt.Fprintf(os.Stdout, "Usage: %s [options]\n", filepath.Base(os.Args[0]))
		fs.PrintDefaults()
		fmt.Fprintln(os.Stdout, "use help/-h/-help/--help show this help message")
	}

	if len(os.Args) < 1 {
		return fmt.Errorf("the command args are incomplete; use [%s help] to show complete commands", filepath.Base(os.Args[0]))
	}
	// 先检查是否显式请求帮助（包括 help 位置参数）
	for _, arg := range os.Args[1:] {
		if arg == "help" || arg == "-h" || arg == "-help" || arg == "--help" {
			fs.Usage()
			return flag.ErrHelp
		}
	}
	// 解析命令行参数
	if err := fs.Parse(os.Args[1:]); err != nil {
		if err == flag.ErrHelp {
			fs.Usage()
		}
		return err
	}
	return nil
}

// buildHttpRequest 生成 http.Request 对象
func (c *cli) buildHttpRequest() (*http.Request, error) {
	if cliVar.url == "" {
		return nil, fmt.Errorf("cli: arg(url) cannot be empty")
	}
	// 请求方法
	cMethod := strings.ToUpper(cliVar.method)
	// 请求URL
	cUrl := cliVar.url
	// 创建 http.Request 对象
	newRequest, err := http.NewRequest(cMethod, cUrl, nil)
	if err != nil {
		return nil, fmt.Errorf("cli: create request: %w", err)
	}

	// 请求协议
	cProto := cliVar.protocol
	if cProto == "" {
		cProto = "HTTP/1.1"
	}
	newRequest.Proto = cProto
	// 请求体
	newRequest.Body = io.NopCloser(strings.NewReader(cliVar.reqBody))
	// 请求头
	cHeader := netx.NewTypeHttpHeader()
	for key, val := range cliVar.vsh {
		cHeader.WithCustomize(key, val)
	}
	for key, val := range cliVar.vah {
		cHeader.WithCustomize(key, val)
	}
	if err := cHeader.Set(newRequest); err != nil {
		return nil, fmt.Errorf("cli: set headers: %w", err)
	}
	return newRequest, nil
}

// // buildHttpResponse 生成 http.ResponseWriter 对象
func (c *cli) buildHttpResponse() http.ResponseWriter {
	return netx.NewStdoutResponseWriter()
}

// InitCookies 加载Cookies到map: 后续交由Cookie组件处理
func (c *cli) InitCookies() {
	// -cookies=cookiename1[value:any,path:string,domain:string,maxAge:int,secure:bool,httpOnly:bool,sameSite:int];cookiename2[...];...
	for name, items := range cliVar.vc {
		// 防止命令端传参不全导致参数 nil
		if items["path"] == nil {
			items["path"] = ""
		}
		if items["domain"] == nil {
			// items["domain"] = dc.GetDomain(false)  // 带端口
			// 注: 如果像上面一样把 Domain 的值赋予 cookie.Domain
			// Go会给出日志提示: net/http: invalid Cookie.Domain "http://pan.example.org"; dropping domain attribute
			// 表示该 cookie 丢弃 domain 属性
			// WIN-749BIOL2BEC:9090 不是有效的 Cookie 域名，因为：
			// 1. Cookie 的 Domain 属性只能包含主机名，不能包含端口
			// 2. 端口信息应该通过其他方式处理
			items["domain"] = c.Host(false) // 使用主机名且不能带端口
		}
		if items["maxAge"] == nil {
			items["maxAge"] = 0
		}
		if items["secure"] == nil {
			items["secure"] = false
		}
		if items["httpOnly"] == nil {
			items["httpOnly"] = true
		}
		if items["sameSite"] == nil {
			items["sameSite"] = 1
		}
		buildCookie := http.Cookie{
			Name:     name,
			Value:    cookieString(items, "value", ""),
			Path:     cookieString(items, "path", "/"),
			Domain:   cookieString(items, "domain", ""),
			MaxAge:   cookieInt(items, "maxAge", 0),
			Secure:   cookieBool(items, "secure", false),
			HttpOnly: cookieBool(items, "httpOnly", true),
			SameSite: http.SameSite(cookieInt(items, "sameSite", 1)),
		}
		c.cookie = append(c.cookie, buildCookie)
	}
}

// cookieString 从 cookie 参数中取字符串
func cookieString(items map[string]any, key, def string) string {
	if val, ok := items[key]; ok {
		if str, ok := val.(string); ok {
			return str
		}
	}
	return def
}

// cookieInt 从 cookie 参数中取整数, 兼容字符串形式
func cookieInt(items map[string]any, key string, def int) int {
	val, ok := items[key]
	if !ok {
		return def
	}
	switch value := val.(type) {
	case int:
		return value
	case string:
		if number, err := strconv.Atoi(value); err == nil {
			return number
		}
	}
	return def
}

// cookieBool 从 cookie 参数中取布尔值, 兼容字符串形式
func cookieBool(items map[string]any, key string, def bool) bool {
	val, ok := items[key]
	if !ok {
		return def
	}
	switch value := val.(type) {
	case bool:
		return value
	case string:
		if flag, err := strconv.ParseBool(value); err == nil {
			return flag
		}
	}
	return def
}
