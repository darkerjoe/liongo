// +----------------------------------------------------------------------
// | darkerjoe [ TheNightGaveMeBlackEyes,ButIUseThemToSearchForLight ]
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Author: darkerjoe <xujoehall@gmail.com> | <gzxuchao@163.com>
// +----------------------------------------------------------------------
// | Description: FuncParseClientIp 解析取得客户端真实IP
// +----------------------------------------------------------------------
package netx

import (
	"net"
	"net/http"
	"strings"
)

func FuncParseClientIp(r *http.Request) string {
	// 1. 从X-REAL-IP头中获取IP
	XRealIp := r.Header.Get("X-REAL-IP")
	if netIp := net.ParseIP(XRealIp); netIp != nil {
		return XRealIp
	}
	// 2. 从 X-FORWARDED-FOR 头中获取IP
	XForwardedFor := r.Header.Get("X-FORWARDED-FOR")
	splitXForwardedFor := strings.SplitSeq(XForwardedFor, ",")
	for ip := range splitXForwardedFor {
		if netIp := net.ParseIP(ip); netIp != nil {
			return ip
		}
	}
	// 3. 从 RemoteAddr 中获取IP
	remoteip, _, err := net.SplitHostPort(r.RemoteAddr)
	if err == nil {
		if netIp := net.ParseIP(remoteip); netIp != nil {
			return remoteip
		}
		// 如果指定了前端代理服务器IP以及其会发送的IP头
		// 则尝试获取前端代理服务器发送过来的真实IP
	}
	return ""
}
