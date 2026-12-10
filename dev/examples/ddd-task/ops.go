package main

import (
	"crypto/subtle"
	"github.com/darkerjoe/liongo/internal/entry/api"
	"strings"
)

// opsAllowed 运维端点访问控制:
// 配置 token 时必须匹配; 未配置时仅允许本机回环地址
func opsAllowed(req api.Request, token string) bool {
	if req == nil {
		return false
	}
	if token != "" {
		provided := strings.TrimSpace(req.HR().Header.Get("X-Ops-Token"))
		if provided == "" {
			auth := strings.TrimSpace(req.HR().Header.Get("Authorization"))
			if strings.HasPrefix(strings.ToLower(auth), "bearer ") {
				provided = strings.TrimSpace(auth[len("Bearer "):])
			}
		}
		return subtle.ConstantTimeCompare([]byte(token), []byte(provided)) == 1
	}
	switch req.ClientIp() {
	case "127.0.0.1", "::1", "localhost":
		return true
	default:
		return false
	}
}
