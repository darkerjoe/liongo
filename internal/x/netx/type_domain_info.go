// +----------------------------------------------------------------------
// | darkerjoe [ TheNightGaveMeBlackEyes,ButIUseThemToSearchForLight ]
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Author: darkerjoe <xujoehall@gmail.com> | <gzxuchao@163.com>
// +----------------------------------------------------------------------
// | Description: TypeDomainInfo 解析后的域名信息结果返回
// +----------------------------------------------------------------------
package netx

// TypeDomainInfo 存储解析后的域名信息
type TypeDomainInfo struct {
	RootDomain string // 根域名，如 "example.org" 或 "example.co.uk"
	Prefix     string // 除去根域名外的所有前置标签，如 "sub" 或 "a.b"
	FirstLabel string // 最左边第一个标签（可能为 * 或 sub）
}
