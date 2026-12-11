// +----------------------------------------------------------------------
// | darkerjoe [ TheNightGaveMeBlackEyes,ButIUseThemToSearchForLight ]
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Author: darkerjoe <xujoehall@gmail.com> | <gzxuchao@163.com>
// +----------------------------------------------------------------------
// | Description: routes.json 配置结构
// +----------------------------------------------------------------------

package config

// RoutesFile configs/routes.json。
type RoutesFile struct {
	Groups []RouteGroup `json:"groups"`
	Routes []RouteSpec  `json:"routes"`
}

// RouteGroup 路由分组。
type RouteGroup struct {
	Prefix string      `json:"prefix"`
	Domain []string    `json:"domain"`
	HTTPS  bool        `json:"https"`
	Routes []RouteSpec `json:"routes"`
}

// RouteSpec 单条路由配置。
type RouteSpec struct {
	ID      string            `json:"id"`
	Method  string            `json:"method"`
	Path    string            `json:"path"`
	Handler string            `json:"handler"`
	Target  string            `json:"target"`
	Ext     []string          `json:"ext"`
	DenyExt []string          `json:"deny_ext"`
	Domain  []string          `json:"domain"`
	HTTPS   bool              `json:"https"`
	Ajax    bool              `json:"ajax"`
	Pjax    bool              `json:"pjax"`
	JSON    bool              `json:"json"`
	Header  map[string]string `json:"header"`
	Regex   map[string]string `json:"regex"`
	Default map[string]string `json:"default"`
	Append  map[string]string `json:"append"`
	Cache   int64             `json:"cache"`
}

// HasRoutes 是否声明了路由。
func (r RoutesFile) HasRoutes() bool {
	return len(r.Routes) > 0 || len(r.Groups) > 0
}
