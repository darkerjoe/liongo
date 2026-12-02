// +----------------------------------------------------------------------
// | darkerjoe [ TheNightGaveMeBlackEyes,ButIUseThemToSearchForLight ]
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Author: darkerjoe <xujoehall@gmail.com> | <gzxuchao@163.com>
// +----------------------------------------------------------------------
// | Description: base 条件字段父类
// +----------------------------------------------------------------------
package condition

import "time"

// 比较操作符 map
var comparison = map[string]string{
	"eq":  "=",
	"ne":  "!=",
	"lt":  "<",
	"lte": "<=", // less than or equal
	"gt":  ">",
	"gte": ">=", // greater than or equal
}

type base struct {
	column string   // 字段名称, 必须与数据库字段名称一致
	condis []string // 预执行语句
	params []any    // 预执行变量
	statem string   // 整查询语句
}

// 统一时间格式
var timeLayout = "2006-01-02 15:04:05"

// SetColumn 设置字段名称
func (b *base) SetColumn(name string) {
	b.column = name
}

// ColumnName 返回条件列名(供构建器做列白名单校验)
func (b *base) ColumnName() string { return b.column }

// 辅助函数：尝试多种时间格式
func (b *base) parseTime(s string) (time.Time, error) {
	// 按优先级尝试常见格式
	formats := []string{
		"2006-01-02",          // 纯日期
		"2006-01-02 15:04:05", // 日期+时间（无时区）
		time.RFC3339,          // "2006-01-02T15:04:05Z"
		"2006-01-02T15:04:05", // 无时区的 RFC3339
	}
	for _, f := range formats {
		if t, err := time.Parse(f, s); err == nil {
			return t, nil
		}
	}
	return time.Time{}, &time.ParseError{Value: s, Layout: "multiple formats"}
}
