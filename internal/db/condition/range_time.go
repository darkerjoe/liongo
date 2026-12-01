// +----------------------------------------------------------------------
// | darkerjoe [ TheNightGaveMeBlackEyes,ButIUseThemToSearchForLight ]
// +----------------------------------------------------------------------
// | Copyright (c) 2019~2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Author: darkerjoe <darkerjoe@proton.me>
// +----------------------------------------------------------------------
// | Description: RangeTime 时间范围字段
// +----------------------------------------------------------------------
package condition

import (
	"encoding/json"
	"time"
)

type RangeTime struct {
	base
	Min *time.Time `json:"start,omitempty"` // 起始
	Max *time.Time `json:"end,omitempty"`   // 结束
}

// 架构函数
func NewRangeTime(column string) *RangeTime {
	ins := &RangeTime{}
	ins.column = column
	return ins
}

// SQL 处理字符串值
// ColumnName 返回条件列名(供构建器做列白名单校验)
func (rt *RangeTime) ColumnName() string { return rt.column }

func (rt *RangeTime) BuildStrSql() string {
	if rt.Min != nil && rt.Max != nil {
		startTime := rt.Min.UTC().Format(timeLayout)
		endTime := rt.Max.UTC().Format(timeLayout)
		return rt.column + " >= '" + startTime + "' AND " + rt.column + " < '" + endTime + "'"
	}
	if rt.Min != nil && rt.Max == nil {
		startTime := rt.Min.UTC().Format(timeLayout)
		return rt.column + " >= '" + startTime + "'"
	}
	if rt.Min == nil && rt.Max != nil {
		endTime := rt.Max.UTC().Format(timeLayout)
		return rt.column + " < '" + endTime + "'"
	}
	return rt.column + " = '" + time.Now().Format(timeLayout) + "'"
}

// SQL 预处理键值对
func (rt *RangeTime) BuildPreSql() (condis []string, params []any) {
	if rt.Min != nil && rt.Max != nil {
		rt.condis = append(rt.condis, rt.column+" >= ? AND "+rt.column+" < ?")
		rt.params = append(rt.params, rt.Min, rt.Max)
	} else if rt.Min != nil && rt.Max == nil {
		rt.condis = append(rt.condis, rt.column+" >= ?")
		rt.params = append(rt.params, rt.Min)
	} else if rt.Min == nil && rt.Max != nil {
		rt.condis = append(rt.condis, rt.column+" < ?")
		rt.params = append(rt.params, rt.Max)
	} else {
		rt.condis = append(rt.condis, rt.column+" = ?")
		rt.params = append(rt.params, time.Now())
	}
	// 也可以匿名返回的: 不可以匿名返回 -\_\- 26.07.03
	return rt.condis, rt.params
}

// 比较方法
func (rt *RangeTime) Scope(value time.Time) bool {
	// 检查下界：value >= Start（如果 Start 不为 nil）
	if rt.Min != nil && value.Before(*rt.Min) {
		return false
	}
	// 检查上界：value < End（如果 End 不为 nil）
	if rt.Max != nil && !value.Before(*rt.Max) { // 等价于 value >= End
		return false
	}
	return true
}

// 自定义 JSON 反序列化, 实现 json.Unmarshaler 接口方法
func (rt *RangeTime) UnmarshalJSON(data []byte) error {
	// 定义一个临时结构体，用于接收原始字符串
	var tmp struct {
		Min string `json:"start"`
		Max string `json:"end"`
	}
	if err := json.Unmarshal(data, &tmp); err != nil {
		return err
	}
	// 解析 start（如果存在）
	if tmp.Min != "" {
		t, err := rt.parseTime(tmp.Min)
		if err != nil {
			return err
		}
		rt.Min = &t
	}
	// 解析 end（如果存在）
	if tmp.Max != "" {
		t, err := rt.parseTime(tmp.Max)
		if err != nil {
			return err
		}
		rt.Max = &t
	}
	return nil
}
