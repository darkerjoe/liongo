// +----------------------------------------------------------------------
// | darkerjoe [ TheNightGaveMeBlackEyes,ButIUseThemToSearchForLight ]
// +----------------------------------------------------------------------
// | Copyright (c) 2019~2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Author: darkerjoe <darkerjoe@proton.me>
// +----------------------------------------------------------------------
// | Description: Expire 表达式条件公共类
// +----------------------------------------------------------------------
package condition

import (
	"cmp"
	"fmt"
	"reflect"
	"strings"
)

type Expire[T cmp.Ordered] struct {
	base
	Expir string `json:"expir"` // 表达式符号
	Value []T    `json:"value"` // 表达式的值
}

// 架构函数
func NewExpire[T cmp.Ordered](column string) *Expire[T] {
	ins := &Expire[T]{}
	ins.column = column
	return ins
}

// SQL 处理字符串值
// ColumnName 返回条件列名(供构建器做列白名单校验)
func (e *Expire[T]) ColumnName() string { return e.column }

func (e *Expire[T]) BuildStrSql() string {
	if e.Expir == "" {
		e.Expir = "eq"
	}
	e.parseExpir(e.Expir)

	return e.statem
}

// SQL 预处理键值对
func (e *Expire[T]) BuildPreSql() (condits []string, params []any) {
	if e.Expir == "" {
		e.Expir = "eq"
	}
	e.parseExpir(e.Expir)

	return e.condis, e.params
}

// Scope 比较方法
func (e *Expire[T]) Scope(value T) bool {
	// 表达式值转小写
	expire := strings.ToLower(e.Expir)
	switch comparison[expire] {
	case "=":
		return value == e.Value[0]
	case "!=":
		return value != e.Value[0]
	case "<":
		return value < e.Value[0]
	case "<=":
		return value <= e.Value[0]
	case ">":
		return value > e.Value[0]
	case ">=":
		return value >= e.Value[0]
	}
	return false
}

// parseExpir 表达式解析
func (e *Expire[T]) parseExpir(expir string) {
	// 转小写
	expir = strings.ToLower(expir)
	// 判断类型是否支持该表达式
	if expir == "like" || expir == "left_like" || expir == "right_like" {
		var zero T
		typeName := reflect.TypeOf(zero).String()
		if typeName != "string" {
			panic(fmt.Sprintf("type(%s) unsupport (%s) expression", typeName, expir))
		}
	}
	switch expir {
	case "in":
		valueLen := len(e.Value)
		condisHold := strings.TrimRight(strings.Repeat(" ?,", valueLen), ",")
		e.condis = append(e.condis, e.column+" IN ( "+condisHold+" )")
		for _, val := range e.Value {
			e.params = append(e.params, val)
		}
		e.statem = e.column + " IN (" + fmt.Sprint(e.Value) + ")"
	case "like":
		e.condis = append(e.condis, e.column+" LIKE ?")
		e.params = append(e.params, "%"+fmt.Sprint(e.Value[0])+"%")
		e.statem = e.column + " LIKE %" + fmt.Sprint(e.Value[0]) + "%"
	case "left_like":
		e.condis = append(e.condis, e.column+" LIKE ?")
		e.params = append(e.params, "%"+fmt.Sprint(e.Value[0]))
		e.statem = e.column + " LIKE %" + fmt.Sprint(e.Value[0])
	case "right_like":
		e.condis = append(e.condis, e.column+" LIKE ?")
		e.params = append(e.params, fmt.Sprint(e.Value[0])+"%")
		e.statem = e.column + " LIKE " + fmt.Sprint(e.Value[0]) + "%"
	default:
		lawExpir := comparison[expir]
		e.condis = append(e.condis, e.column+" "+lawExpir+" ?")
		e.params = append(e.params, e.Value[0])
		e.statem = e.column + " " + lawExpir + " " + fmt.Sprint(e.Value[0])
	}
}
