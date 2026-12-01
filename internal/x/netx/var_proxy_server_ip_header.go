// +----------------------------------------------------------------------
// | darkerjoe [ TheNightGaveMeBlackEyes,ButIUseThemToSearchForLight ]
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Author: darkerjoe <xujoehall@gmail.com> | <gzxuchao@163.com>
// +----------------------------------------------------------------------
// | Description: VarProxyServerIpHeader 代理服务IP头列表
// +----------------------------------------------------------------------
package netx

var VarProxyServerIpHeader = map[string]bool{
	"HTTP_X_REAL_IP":           true,
	"HTTP_X_FORWARDED_FOR":     true,
	"HTTP_CLIENT_IP":           true,
	"HTTP_X_CLIENT_IP":         true,
	"HTTP_X_CLUSTER_CLIENT_IP": true,
}
