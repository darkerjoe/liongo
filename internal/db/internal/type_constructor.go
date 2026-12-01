// +----------------------------------------------------------------------
// | darkerjoe [ TheNightGaveMeBlackEyes,ButIUseThemToSearchForLight ]
// +----------------------------------------------------------------------
// | Copyright (c) 2019~2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Author: darkerjoe <darkerjoe@proton.me>
// +----------------------------------------------------------------------
// | Description: Constructor SQL构造器
// +----------------------------------------------------------------------
package internal

type Constructor struct {
	Condis []string // 预执行语句
	Params []any    // 预执行变量
	Statem []string // 整查询语句
}

// 清空数据
func (c *Constructor) Clear() {
	c.Condis = []string{}
	c.Params = []any{}
	c.Statem = []string{}
}
