// +----------------------------------------------------------------------
// | darkerjoe [ TheNightGaveMeBlackEyes,ButIUseThemToSearchForLight ]
// +----------------------------------------------------------------------
// | Copyright (c) 2019~2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Author: darkerjoe <darkerjoe@proton.me>
// +----------------------------------------------------------------------
// | Description: Range 公共范围条件类
// +----------------------------------------------------------------------
package condition

import (
	"cmp"
	"fmt"
)

type Range[T cmp.Ordered] struct {
	base
	Min *T `json:"min,omitempty"` // 最小值
	Max *T `json:"max,omitempty"` // 最大值
}

// 架构函数
func NewRange[T cmp.Ordered](column string) *Range[T] {
	ins := &Range[T]{}
	ins.column = column
	return ins
}

// SQL 处理字符串值
// ColumnName 返回条件列名(供构建器做列白名单校验)
func (n *Range[T]) ColumnName() string { return n.column }

func (n *Range[T]) BuildStrSql() string {
	if n.Min != nil && n.Max != nil {
		return fmt.Sprintf(
			" %s %s %v AND %s %s %v ",
			n.column, comparison["ge"], *n.Min,
			n.column, comparison["lt"], *n.Max,
		)
	}
	if n.Min != nil && n.Max == nil {
		return fmt.Sprintf(" %s %s %v ", n.column, comparison["ge"], *n.Min)
	}
	if n.Min == nil && n.Max != nil {
		return fmt.Sprintf(" %s %s %v ", n.column, comparison["lt"], *n.Max)
	}
	return ""
}

// SQL 预处理键值对
func (n *Range[T]) BuildPreSql() (condis []string, params []any) {
	if n.Min != nil && n.Max != nil {
		n.condis = append(n.condis, n.column+" >= ? AND "+n.column+" < ?")
		n.params = append(n.params, *n.Min, *n.Max)
		return n.condis, n.params
	}
	if n.Min != nil && n.Max == nil {
		n.condis = append(n.condis, n.column+" >= ?")
		n.params = append(n.params, *n.Min)
		return n.condis, n.params
	}
	if n.Min == nil && n.Max != nil {
		n.condis = append(n.condis, n.column+" < ?")
		n.params = append(n.params, *n.Max)
		return n.condis, n.params
	}
	return nil, nil
}

// Scope 判断是否在范围内（左闭右开
func (n *Range[T]) Scope(value T) bool {
	if n.Min != nil && value < *n.Min {
		return false
	}
	if n.Max != nil && value >= *n.Max { // 右开
		return false
	}
	return true
}
