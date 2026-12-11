// +----------------------------------------------------------------------
// | darkerjoe [ TheNightGaveMeBlackEyes,ButIUseThemToSearchForLight ]
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Author: darkerjoe <xujoehall@gmail.com> | <gzxuchao@163.com>
// +----------------------------------------------------------------------
// | Description: Recorder SQL记录器
// +----------------------------------------------------------------------

package internal

type Recorder struct {
	Field string      // 指定字段
	Where Constructor // 指定条件
	Data  Constructor // 更新数据
	Order string      // 指定排序

	Error []error // 执行错误记录

	Const Constructor // 最终生成的SQL执行语句
}

// 清空 Where 数据
func (r *Recorder) ClearWhere() {
	r.Where.Clear()
}

// 清空 Data 数据
func (r *Recorder) ClearData() {
	r.Data.Clear()
}

// 清空 Const 数据
func (r *Recorder) ClearConst() {
	r.Const.Clear()
}
