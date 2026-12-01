// +----------------------------------------------------------------------
// | darkerjoe [ TheNightGaveMeBlackEyes,ButIUseThemToSearchForLight ]
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Author: darkerjoe <xujoehall@gmail.com> | <gzxuchao@163.com>
// +----------------------------------------------------------------------
// | Description: TypeHttpHeader HTTP header 结构类
// +----------------------------------------------------------------------
package netx

import (
	"fmt"
	"maps"
	"net/http"
)

// 默认属性
var def = map[string]string{
	"Accept":           `text/html,application/xhtml+xml,application/xml;q=0.9,image/avif,image/webp,image/apng,*/*;q=0.8,application/signed-exchange;v=b3;q=0.7`,
	"Accept-Encoding":  `gzip, deflate, br, zstd`,
	"Accept-Language":  `zh-CN,zh;q=0.9,en;q=0.8,zh-TW;q=0.7`,
	"Cache-Control":    `max-age=0`,
	"connection":       `keep-alive`,
	"host":             ``,
	"sec-ch-ua":        `"Chromium";v="148", "Google Chrome";v="148", "Not/A)Brand";v="99"`,
	"sec-ch-ua-mobile": `?0`,
	// "sec-ch-ua-mobile": "?0",
	"sec-ch-ua-platform":        `Windows`,
	"sec-fetch-dest":            `document`,
	"sec-fetch-mode":            `navigate`,
	"sec-fetch-site":            `none`,
	"sec-fetch-user":            `?1`,
	"upgrade-insecure-requests": `1`,
	"user-agent":                `Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/148.0.0.0 Safari/537.36`,
}

type TypeHttpHeader struct {
	options map[string]string
}

// 架构函数
func NewTypeHttpHeader() *TypeHttpHeader {
	ins := &TypeHttpHeader{options: make(map[string]string)}
	ins.options = def
	return ins
}

// Get 返回 HTTP Header
func (t *TypeHttpHeader) Get() map[string]string {
	return t.options
}

// Set 加入 HTTP Header
func (t *TypeHttpHeader) Set(r *http.Request) error {
	if r == nil {
		return fmt.Errorf("illegal argus(r), the type is %v", r)
	}
	for key, val := range t.options {
		r.Header.Add(key, val)
	}
	return nil
}

// WithCustomize 自定义 header
func (t *TypeHttpHeader) WithCustomize(key, value string) *TypeHttpHeader {
	data := map[string]string{key: value}
	// 使用 maps.Copy 为了防止多个默认值
	maps.Copy(t.options, data)
	return t
}

// WithAccept
func (t *TypeHttpHeader) WithAccept(value string) *TypeHttpHeader {
	data := map[string]string{"Accept": value}
	maps.Copy(t.options, data)
	return t
}

// WithAcceptEncoding
func (t *TypeHttpHeader) WithAcceptEncoding(value string) *TypeHttpHeader {
	data := map[string]string{"Accept-Encoding": value}
	maps.Copy(t.options, data)
	return t
}

// WithAcceptLanguage
func (t *TypeHttpHeader) WithAcceptLanguage(value string) *TypeHttpHeader {
	data := map[string]string{"Accept-Language": value}
	maps.Copy(t.options, data)
	return t
}

// WithCacheControl
func (t *TypeHttpHeader) WithCacheControl(value int) *TypeHttpHeader {
	data := map[string]string{"Cache-Control": fmt.Sprintf("max-age=%d", value)}
	maps.Copy(t.options, data)
	return t
}

// WithConnection
func (t *TypeHttpHeader) WithConnection(value string) *TypeHttpHeader {
	data := map[string]string{"connection": value}
	maps.Copy(t.options, data)
	return t
}

// WithHost
func (t *TypeHttpHeader) WithHost(value string) *TypeHttpHeader {
	data := map[string]string{"Host": value}
	maps.Copy(t.options, data)
	return t
}

// WithUserAgent
func (t *TypeHttpHeader) WithUserAgent(value string) *TypeHttpHeader {
	data := map[string]string{"User-Agent": value}
	maps.Copy(t.options, data)
	return t
}
