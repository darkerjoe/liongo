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

// buildConditionFor 按字段类型构造 DbCondition
func buildConditionFor(m *meta, spec conditionSpec) (core.DbCondition, error) {
	isStringOp := spec.op == "like" || spec.op == "left_like" || spec.op == "right_like"
	if isStringOp && len(spec.values) != 1 {
		return nil, fmt.Errorf("orm: %s requires exactly one value", spec.op)
	}
	if spec.op == "in" && len(spec.values) == 0 {
		return nil, fmt.Errorf("orm: in requires at least one value")
	}

	field := m.byColumn[spec.column]
	if field == nil {
		return nil, fmt.Errorf("orm: unknown column %q", spec.column)
	}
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

// inCondition 通用 IN 条件(预加载/关联表使用)
type inCondition struct {
	column string
	values []any
}

func (c inCondition) ColumnName() string { return c.column }

func (c inCondition) BuildPreSql() ([]string, []any) {
	placeholders := make([]string, len(c.values))
	for i := range placeholders {
		placeholders[i] = "?"
	}
	return []string{c.column + " IN ( " + strings.Join(placeholders, ",") + " )"}, c.values
}

func (c inCondition) BuildStrSql() string {
	values := make([]string, len(c.values))
	for i, value := range c.values {
		values[i] = fmt.Sprint(value)
	}
	return c.column + " IN (" + strings.Join(values, ",") + ")"
}

// nullCondition IS NULL 条件(软删除过滤)
type nullCondition struct {
	column string
}

func (c nullCondition) ColumnName() string { return c.column }

func (c nullCondition) BuildPreSql() ([]string, []any) {
	return []string{c.column + " IS NULL"}, nil
}

func (c nullCondition) BuildStrSql() string { return c.column + " IS NULL" }
