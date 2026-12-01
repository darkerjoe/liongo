// +----------------------------------------------------------------------
// | darkerjoe [ TheNightGaveMeBlackEyes,ButIUseThemToSearchForLight ]
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Author: darkerjoe <xujoehall@gmail.com> | <gzxuchao@163.com>
// +----------------------------------------------------------------------
// | Description: ExtractLanguage|SanitizeLanguage|ParseAcceptLanguage
// +----------------------------------------------------------------------
package netx

import (
	"net/http"
	"regexp"
	"strings"
)

// ExtractLanguage 从 HTTP 请求中提取用户语言，优先级：请求参数 > Cookie > Accept-Language 头
// paramKey: 请求参数中的语言键名，如 "lang"
// cookieKey: Cookie 中的语言键名，如 "lang"
// 返回一个字符串，例如 "zh-CN", "en", "zh-TW" 等，可能为空字符串
func ExtractLang(r *http.Request, paramKey, cookieKey string) string {
	// 1. 从 Query 中检测语种
	if lang := r.URL.Query().Get(paramKey); lang != "" {
		return SanitizeLanguage(lang)
	}
	// 2. 从 Path 中检测语种 @todo
	// 2. 从 Cookie 中检测语种
	if cookie, err := r.Cookie(cookieKey); err == nil && cookie.Value != "" {
		return SanitizeLanguage(cookie.Value)
	}
	// 3. 从 Header 中检测语种
	acceptLang := r.Header.Get("Accept-Language")
	if acceptLang == "" {
		return ""
	}
	return ParseAcceptLanguage(acceptLang)
}

// SanitizeLanguage 清洗语言字符串，只保留字母、数字、连字符、下划线，并限制长度
func SanitizeLanguage(lang string) string {
	// 只允许 a-z, A-Z, 0-9, '-', '_'
	reg := regexp.MustCompile(`[^a-zA-Z0-9_-]`)
	cleaned := reg.ReplaceAllString(lang, "")
	// 限制最长 20 个字符，防止恶意输入
	if len(cleaned) > 20 {
		cleaned = cleaned[:20]
	}
	return cleaned
}

// ParseAcceptLanguage 简单解析 Accept-Language 头，返回第一个有效的语言标签（忽略权重）
// 例如 "zh-CN,zh;q=0.9,en;q=0.8" -> "zh-CN"
func ParseAcceptLanguage(acceptHeader string) string {
	// 按逗号分隔
	parts := strings.Split(acceptHeader, ",")
	if len(parts) == 0 {
		return ""
	}
	// 取第一部分
	first := strings.TrimSpace(parts[0])
	// 去除权重部分（分号后）
	if idx := strings.Index(first, ";"); idx != -1 {
		first = first[:idx]
	}
	// 去除可能存在的空格
	first = strings.TrimSpace(first)
	// 返回清洗之后的字符串
	return SanitizeLanguage(first)
}
