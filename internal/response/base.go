// +----------------------------------------------------------------------
// | darkerjoe [ TheNightGaveMeBlackEyes,ButIUseThemToSearchForLight ]
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Author: darkerjoe <xujoehall@gmail.com> | <gzxuchao@163.com>
// +----------------------------------------------------------------------
// | Description: base 请求响应组件类型基础类
// +----------------------------------------------------------------------
package response

import (
	"errors"
	"github.com/darkerjoe/liongo/apientry"
	"net/http"
)

// 子类接口
type subclass interface {
	// Write 写入响应
	Write() error
}

type base struct {
	request    apientry.Request
	code       int         // 状态码
	data       any         // 响应数据
	page       int         // 分页
	headers    http.Header // HTTP 响应头
	isRendered bool        // 是否已输出过内容
	subclass   subclass    // 存储子类抽象方法
}

// 初始化方法
func (b *base) initialize(request apientry.Request) {
	b.request = request
	b.headers = make(http.Header)
	b.isRendered = false
}

// registerSubclass 注册子类
func (b *base) registerSubclass(child subclass) {
	b.subclass = child
}

// 响应输出
// 此方法先把内存中的响应头与状态码落到 http.ResponseWriter, 再调用子类写入响应体
func (b *base) Send() error {
	if b.isRendered {
		return errors.New("response already written")
	}
	w := b.request.RW()
	for key, values := range b.headers {
		for _, val := range values {
			w.Header().Add(key, val)
		}
	}
	if b.code > 0 {
		w.WriteHeader(b.code)
	}
	b.isRendered = true
	return b.subclass.Write()
}

// Header 返回响应头
func (b *base) Header(key string) string {
	return b.headers.Get(key)
}

// SetHeaders 设置响应头
func (b *base) SetHeaders(key, val string) apientry.Response {
	// 注意: 原实现用 `val := b.headers.Get(key)` 遮蔽了入参 val, 导致写入空值
	b.headers.Set(key, val)
	return b
}

// Data 返回响应数据
func (b *base) Data() any {
	return b.data
}

// SetData 设置响应数据
func (b *base) SetData(data any) apientry.Response {
	b.data = data
	return b
}

// Code 返回响应码
func (b *base) Code() int {
	return b.code
}

// SetCode 设置响应码
func (b *base) SetCode(code int) apientry.Response {
	b.code = code
	return b
}

// Page 返回分页数
func (b *base) Page() int {
	return b.page
}

// SetPage 设置分页数
func (b *base) SetPage(page int) apientry.Response {
	b.page = page
	return b
}

// ---------- 常用头信息快捷设置方法集
func (b *base) contentType(val string) {
	b.SetHeaders("Content-Type", val)
}
