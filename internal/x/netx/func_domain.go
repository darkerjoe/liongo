// +----------------------------------------------------------------------
// | darkerjoe [ TheNightGaveMeBlackEyes,ButIUseThemToSearchForLight ]
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Author: darkerjoe <xujoehall@gmail.com> | <gzxuchao@163.com>
// +----------------------------------------------------------------------
// | Description: FuncParseDomain|FuncFindRootDomain|FuncCleanDomain 域名处理助手函数集
// +----------------------------------------------------------------------
package netx

import (
	"net/url"
	"strings"
)

// 将后缀列表转为 map 以加快查找
var suffixMap map[string]bool

func init() {
	suffixMap = make(map[string]bool)
	for _, s := range VarDomainPublicSuffix {
		suffixMap[s] = true
	}
}

// FuncParseDomain 从域名字符串中提取相关信息
func FuncParseDomain(raw string) TypeDomainInfo {
	cleaned := FuncCleanDomain(raw)
	if cleaned == "" {
		return TypeDomainInfo{}
	}

	labels := strings.Split(cleaned, ".")
	// 过滤空标签（如尾部点）
	var parts []string
	for _, p := range labels {
		if p != "" {
			parts = append(parts, p)
		}
	}
	if len(parts) == 0 {
		return TypeDomainInfo{}
	}
	if len(parts) == 1 {
		return TypeDomainInfo{RootDomain: parts[0]}
	}

	// 从右向左尝试匹配公共后缀
	rootDomain := FuncFindRootDomain(parts)
	if rootDomain == "" {
		// 未匹配，回退到简单规则：取最后两个标签
		rootParts := parts[len(parts)-2:]
		rootDomain = strings.Join(rootParts, ".")
	}

	// 提取前缀和首个标签
	// 注意：如果根域是最后两个标签，则前缀是除去最后两个标签以外的部分
	// 如果根域是匹配的公共后缀+其左侧标签，则前缀应除去这些标签
	// 简单实现：先找到根域在原始字符串中的位置
	// 构建完整域名（重建）
	full := strings.Join(parts, ".")
	// 查找根域出现的位置
	if strings.HasSuffix(full, rootDomain) {
		prefix := strings.TrimSuffix(full, rootDomain)
		prefix = strings.TrimSuffix(prefix, ".")
		var firstLabel string
		if prefix != "" {
			// 首个标签是前缀的第一个标签
			prefixLabels := strings.Split(prefix, ".")
			if len(prefixLabels) > 0 {
				firstLabel = prefixLabels[0]
			}
		}
		return TypeDomainInfo{
			RootDomain: rootDomain,
			Prefix:     prefix,
			FirstLabel: firstLabel,
		}
	}

	// 降级：如果找不到，则按简单规则再处理一遍
	rootParts := parts[len(parts)-2:]
	rootDomain = strings.Join(rootParts, ".")
	prefixParts := parts[:len(parts)-2]
	prefix := strings.Join(prefixParts, ".")
	firstLabel := ""
	if len(prefixParts) > 0 {
		firstLabel = prefixParts[0]
	}
	return TypeDomainInfo{
		RootDomain: rootDomain,
		Prefix:     prefix,
		FirstLabel: firstLabel,
	}
}

// FuncFindRootDomain 尝试匹配公共后缀，返回注册域（公共后缀+左侧一个标签）
func FuncFindRootDomain(parts []string) string {
	// 从最长的可能后缀开始尝试（即从右向左逐渐增加标签数）
	// 限制最大尝试标签数为 5（避免过长）
	maxTry := len(parts)
	if maxTry > 5 {
		maxTry = 5
	}
	// 尝试不同的后缀长度（从长到短）
	for tryLen := maxTry; tryLen >= 1; tryLen-- {
		if tryLen > len(parts)-1 {
			continue
		}
		// 取最后 tryLen 个标签作为候选后缀
		suffixCandidates := parts[len(parts)-tryLen:]
		suffix := strings.Join(suffixCandidates, ".")
		if suffixMap[suffix] {
			// 匹配到公共后缀，取它前面的一个标签作为根域的一部分
			if len(parts)-tryLen-1 >= 0 {
				// 注册域 = 前一个标签 + "." + 后缀
				rootParts := parts[len(parts)-tryLen-1:]
				return strings.Join(rootParts, ".")
			}
			// 如果没有前面的标签，则整个域名就是后缀（不会发生）
			return suffix
		}
	}
	return ""
}

// FuncCleanDomain 去除协议、端口、路径等非域名部分
func FuncCleanDomain(raw string) string {
	// 去除协议
	if strings.Contains(raw, "://") {
		u, err := url.Parse(raw)
		if err == nil && u.Host != "" {
			raw = u.Host
		}
	}
	// 去除端口
	if idx := strings.LastIndex(raw, ":"); idx != -1 {
		// 处理 IPv6 地址（含有 '[' 和 ']'）
		if !strings.Contains(raw, "[") {
			raw = raw[:idx]
		}
	}
	// 去除可能的路径
	if idx := strings.Index(raw, "/"); idx != -1 {
		raw = raw[:idx]
	}
	return raw
}
