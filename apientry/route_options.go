// +----------------------------------------------------------------------
// | darkerjoe [ TheNightGaveMeBlackEyes,ButIUseThemToSearchForLight ]
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Author: darkerjoe <gzxuchao@163.com>
// +----------------------------------------------------------------------
// | Description: 路由扩展配置
// +----------------------------------------------------------------------
package apientry

// RouteOptions 路由约束/扩展配置。
type RouteOptions struct {
	ID      string
	Ext     []string
	DenyExt []string
	Domain  []string
	HTTPS   bool
	Ajax    bool
	Pjax    bool
	JSON    bool
	Header  map[string]string
	Regex   map[string]string
	Default map[string]string
	Append  map[string]string
	Cache   int64
}
