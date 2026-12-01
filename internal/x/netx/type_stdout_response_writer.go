// +----------------------------------------------------------------------
// | darkerjoe [ TheNightGaveMeBlackEyes,ButIUseThemToSearchForLight ]
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Author: darkerjoe <xujoehall@gmail.com> | <gzxuchao@163.com>
// +----------------------------------------------------------------------
// | Description: 自定义实现 http.ResponseWriter 接口
// |              1. write 方法重定向到 os.Stdout
// |              2. 主要用于 cli 请求, 代替 http.ResponseWriter 接口
// +----------------------------------------------------------------------
package netx

import (
	"fmt"
	"net/http"
	"os"
)

type TypeStdoutResponseWriter struct {
	header http.Header // 存储响应头
	status int         // 存储状态码
}

// 架构函数
func NewStdoutResponseWriter() *TypeStdoutResponseWriter {
	return &TypeStdoutResponseWriter{
		header: make(http.Header),
		status: http.StatusOK, // 默认状态码 200
	}
}

// Header 实现 http.ResponseWriter.Header()，返回 header 映射
func (w *TypeStdoutResponseWriter) Header() http.Header {
	return w.header
}

// WriteHeader 实现 http.ResponseWriter.WriteHeader()
// 它会输出状态码到控制台（可选），并记录状态码
func (w *TypeStdoutResponseWriter) WriteHeader(statusCode int) {
	w.status = statusCode
	// 将状态码打印到标准错误（或标准输出），便于调试
	fmt.Fprintf(os.Stderr, "HTTP Status: %d\n", statusCode)
}

// Write 实现 http.ResponseWriter.Write()
// 它将数据写入 os.Stdout，同时自动调用 WriteHeader(200)（如果未显式调用）
func (w *TypeStdoutResponseWriter) Write(data []byte) (int, error) {
	// 如果尚未调用 WriteHeader，则在第一次写入时自动设置状态码 200
	if w.status == 0 {
		w.WriteHeader(http.StatusOK)
	}
	// 写入到标准输出
	return os.Stdout.Write(data)
}
