// +----------------------------------------------------------------------
// | darkerjoe [ TheNightGaveMeBlackEyes,ButIUseThemToSearchForLight ]
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Author: darkerjoe <xujoehall@gmail.com> | <gzxuchao@163.com>
// +----------------------------------------------------------------------
// | Description: ExpireTime 时间表达式字段
// +----------------------------------------------------------------------

package condition

import (
	"encoding/json"
	"fmt"
	"strings"
	"time"
)

type ExpireTime struct {
	base
	Expir string      `json:"expir"` // 表达式符号
	Value []time.Time `json:"value"` // 表达式的值
}

// NewExpireTime 架构函数
func NewExpireTime(column string) *ExpireTime {
	ins := &ExpireTime{}
	ins.SetColumn(column)
	return ins
}

func (et *ExpireTime) BuildStrSql() string {
	if et.Expir == "" {
		et.Expir = "eq"
	}
	if et.Value == nil {
		et.Value = []time.Time{time.Now()}
	}
	// 执行表达式解析
	et.parseExpir(et.Expir)
	// 返回值
	return et.statem
}

// SQL 预处理键值对
func (et *ExpireTime) BuildPreSql() (condits []string, params []any) {
	if et.Expir == "" {
		et.Expir = "eq"
	}
	if et.Value == nil {
		et.Value = []time.Time{time.Now()}
	}
	// 执行表达式解析
	et.parseExpir(et.Expir)
	// 返回值
	return et.condis, et.params
}

// Scope 比较方法
func (et *ExpireTime) Scope(value time.Time) bool {
	// 表达式值转小写
	expire := strings.ToLower(et.Expir)
	switch comparison[expire] {
	case "=":
		return value.UTC().Format(timeLayout) == et.Value[0].UTC().Format(timeLayout)
	case "!=":
		return value.UTC().Format(timeLayout) != et.Value[0].UTC().Format(timeLayout)
	case "<":
		return value.UTC().Format(timeLayout) < et.Value[0].UTC().Format(timeLayout)
	case "<=":
		return value.UTC().Format(timeLayout) <= et.Value[0].UTC().Format(timeLayout)
	case ">":
		return value.UTC().Format(timeLayout) > et.Value[0].UTC().Format(timeLayout)
	case ">=":
		return value.UTC().Format(timeLayout) >= et.Value[0].UTC().Format(timeLayout)
	}
	return false
}

// parseExpir 表达式解析
func (et *ExpireTime) parseExpir(expir string) {
	// 转小写
	expir = strings.ToLower(expir)
	// 判断类型是否支持该表达式
	if expir == "like" || expir == "left_like" || expir == "right_like" {
		panic(fmt.Sprintf("type(time.Time) unsupport (%s) expression", expir))
	}

	switch expir {
	case "in":
		valueLen := len(et.Value)
		placehold := strings.TrimRight(strings.Repeat(" ?,", valueLen), ",")
		et.condis = append(et.condis, et.column+" IN ( "+placehold+" )")
		// 逐元素追加参数, 与占位符数量保持一致
		for _, item := range et.Value {
			et.params = append(et.params, item)
		}
		et.statem = et.column + " IN ( "
		var timeItem string
		for _, val := range et.Value {
			timeItem = timeItem + val.UTC().Format(timeLayout) + ", "
		}
		et.statem += strings.TrimRight(timeItem, ", ") + " )"
	default:
		lawExpir := comparison[expir]
		et.condis = append(et.condis, et.column+" "+lawExpir+" ?")
		et.params = append(et.params, et.Value[0])
		et.statem = et.column + " " + lawExpir + " " + et.Value[0].UTC().Format(timeLayout)
	}
}

// 自定义 JSON 反序列化, 实现 json.Unmarshaler 接口方法
func (et *ExpireTime) UnmarshalJSON(data []byte) error {
	// 定义一个临时结构体，用于接收原始字符串
	var tmp struct {
		Value string `json:"value"`
	}
	if err := json.Unmarshal(data, &tmp); err != nil {
		return err
	}
	// 解析 Value（如果存在）
	if tmp.Value != "" {
		if strings.Contains(tmp.Value, ",") {
			rawSegments := strings.Split(tmp.Value, ",")
			var segments []string
			// 去掉空值
			for _, segment := range rawSegments {
				if segment != "" {
					segments = append(segments, segment)
				}
			}
			for _, seg := range segments {
				t, err := et.parseTime(seg)
				if err != nil {
					return err
				}
				et.Value = append(et.Value, t)
			}
		} else {
			t, err := et.parseTime(tmp.Value)
			if err != nil {
				return err
			}
			et.Value = append(et.Value, t)
		}
	}
	return nil
}
