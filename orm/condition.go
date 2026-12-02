// +----------------------------------------------------------------------
// | darkerjoe [ TheNightGaveMeBlackEyes,ButIUseThemToSearchForLight ]
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Author: darkerjoe <gzxuchao@163.com>
// +----------------------------------------------------------------------
// | Description: ORM 查询条件
// +----------------------------------------------------------------------
package orm

import (
	"fmt"
	"reflect"
	"strings"
	"time"

	"github.com/darkerjoe/liongo/core"
	"github.com/darkerjoe/liongo/internal/db/condition"
)

var allowedOps = map[string]bool{
	"eq": true, "ne": true, "lt": true, "lte": true,
	"gt": true, "gte": true, "in": true,
	"like": true, "left_like": true, "right_like": true,
}

type conditionSpec struct {
	column string
	op     string
	values []any
}

// buildCondition 按字段类型构造 DbCondition
func (r *Repository[T]) buildCondition(spec conditionSpec) (core.DbCondition, error) {
	isStringOp := spec.op == "like" || spec.op == "left_like" || spec.op == "right_like"
	if isStringOp && len(spec.values) != 1 {
		return nil, fmt.Errorf("orm: %s requires exactly one value", spec.op)
	}
	if spec.op == "in" && len(spec.values) == 0 {
		return nil, fmt.Errorf("orm: in requires at least one value")
	}

	field := r.meta.byColumn[spec.column]
	switch field.typ.Kind() {
	case reflect.String:
		values := make([]string, len(spec.values))
		for i, value := range spec.values {
			values[i] = fmt.Sprint(value)
		}
		expr := condition.NewExpire[string](spec.column)
		expr.Expir = spec.op
		expr.Value = values
		return expr, nil
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		values := make([]int64, 0, len(spec.values))
		for _, value := range spec.values {
			number, err := toInt64(value)
			if err != nil {
				return nil, fmt.Errorf("orm: %s expects integer: %w", spec.column, err)
			}
			values = append(values, number)
		}
		expr := condition.NewExpire[int64](spec.column)
		expr.Expir = spec.op
		expr.Value = values
		return expr, nil
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
		values := make([]uint64, 0, len(spec.values))
		for _, value := range spec.values {
			number, err := toUint64(value)
			if err != nil {
				return nil, fmt.Errorf("orm: %s expects unsigned integer: %w", spec.column, err)
			}
			values = append(values, number)
		}
		expr := condition.NewExpire[uint64](spec.column)
		expr.Expir = spec.op
		expr.Value = values
		return expr, nil
	case reflect.Float32, reflect.Float64:
		values := make([]float64, 0, len(spec.values))
		for _, value := range spec.values {
			number, err := toFloat64(value)
			if err != nil {
				return nil, fmt.Errorf("orm: %s expects number: %w", spec.column, err)
			}
			values = append(values, number)
		}
		expr := condition.NewExpire[float64](spec.column)
		expr.Expir = spec.op
		expr.Value = values
		return expr, nil
	}

	if field.typ == reflect.TypeOf(time.Time{}) {
		values := make([]time.Time, 0, len(spec.values))
		for _, value := range spec.values {
			parsed, err := parseTimeValue(value)
			if err != nil {
				return nil, fmt.Errorf("orm: %s expects time: %w", spec.column, err)
			}
			values = append(values, parsed)
		}
		expr := condition.NewExpireTime(spec.column)
		expr.Expir = spec.op
		expr.Value = values
		return expr, nil
	}
	return nil, fmt.Errorf("orm: operator %s is not supported for column %s", spec.op, spec.column)
}

func normalizeOp(op string) string {
	op = strings.ToLower(strings.TrimSpace(op))
	switch op {
	case "=", "==":
		return "eq"
	case "!=", "<>":
		return "ne"
	}
	return op
}
