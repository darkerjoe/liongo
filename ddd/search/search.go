// +----------------------------------------------------------------------
// | darkerjoe [ TheNightGaveMeBlackEyes,ButIUseThemToSearchForLight ]
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Author: darkerjoe <xujoehall@gmail.com> | <gzxuchao@163.com>
// +----------------------------------------------------------------------
// | Description: 通用多条件搜索(Schema + Filter -> DbCondition)
// +----------------------------------------------------------------------

package search

import (
	"encoding/json"
	"fmt"
	"math"
	"strconv"
	"strings"
	"time"

	"github.com/darkerjoe/liongo/v8/core"
	"github.com/darkerjoe/liongo/v8/internal/db/condition"
)

// FieldType 可搜索字段类型
type FieldType uint8

const (
	String FieldType = iota
	Int
	Float
	Time
)

// FieldSpec 字段定义
type FieldSpec struct {
	Column string
	Type   FieldType
	Ops    []string // 为空时使用该类型的默认操作符
}

// Schema 上下文搜索白名单, key 为客户端字段名
type Schema map[string]FieldSpec

// Filter 单个搜索条件
type Filter struct {
	Field  string `json:"field"`
	Op     string `json:"op"`
	Value  any    `json:"value,omitempty"`
	Values []any  `json:"values,omitempty"`
	From   any    `json:"from,omitempty"`
	To     any    `json:"to,omitempty"`
}

// OrderBy 排序
type OrderBy struct {
	Field     string `json:"field"`
	Direction string `json:"direction"`
}

// Request 搜索请求
type Request struct {
	Where  []Filter  `json:"where"`
	Order  []OrderBy `json:"order"`
	Fields []string  `json:"fields"`
	Page   int       `json:"page"`
	Size   int       `json:"size"`
}

// Query 搜索查询, 交给 Repository
type Query struct {
	Conditions []core.DbCondition
	Order      []OrderBy
	Fields     []string
	Limit      int
	Offset     int
	Page       int
	Size       int
}

// Builder 搜索条件构造器
type Builder struct{}

// NewBuilder 创建构造器
func NewBuilder() *Builder {
	return &Builder{}
}

// Build 校验并构造查询
func (b *Builder) Build(schema Schema, req Request) (Query, error) {
	normalized, err := normalizeSchema(schema)
	if err != nil {
		return Query{}, err
	}

	query := Query{Page: req.Page, Size: req.Size}
	for _, filter := range req.Where {
		item, err := buildCondition(normalized, filter)
		if err != nil {
			return Query{}, err
		}
		query.Conditions = append(query.Conditions, item)
	}

	for _, order := range req.Order {
		spec, ok := normalized[strings.ToLower(strings.TrimSpace(order.Field))]
		if !ok {
			return Query{}, fmt.Errorf("search: unknown order field %q", order.Field)
		}
		direction := strings.ToUpper(strings.TrimSpace(order.Direction))
		if direction == "" {
			direction = "ASC"
		}
		if direction != "ASC" && direction != "DESC" {
			return Query{}, fmt.Errorf("search: order direction must be ASC or DESC")
		}
		query.Order = append(query.Order, OrderBy{Field: spec.Column, Direction: direction})
	}

	for _, field := range req.Fields {
		field = strings.ToLower(strings.TrimSpace(field))
		if field == "*" {
			query.Fields = nil
			break
		}
		spec, ok := normalized[field]
		if !ok {
			return Query{}, fmt.Errorf("search: unknown select field %q", field)
		}
		query.Fields = append(query.Fields, spec.Column)
	}

	page := req.Page
	if page <= 0 {
		page = 1
	}
	size := req.Size
	if size <= 0 {
		size = 20
	}
	if size > 200 {
		size = 200
	}
	query.Page = page
	query.Size = size
	query.Limit = size
	query.Offset = (page - 1) * size
	return query, nil
}

func normalizeSchema(schema Schema) (map[string]FieldSpec, error) {
	if len(schema) == 0 {
		return nil, fmt.Errorf("search: schema is empty")
	}
	normalized := make(map[string]FieldSpec, len(schema))
	for name, spec := range schema {
		name = strings.ToLower(strings.TrimSpace(name))
		if name == "" {
			return nil, fmt.Errorf("search: empty field name")
		}
		if strings.TrimSpace(spec.Column) == "" {
			return nil, fmt.Errorf("search: field %q has empty column", name)
		}
		if spec.Type > Time {
			return nil, fmt.Errorf("search: field %q has invalid type", name)
		}
		for _, op := range spec.Ops {
			if !validOp(strings.ToLower(strings.TrimSpace(op))) {
				return nil, fmt.Errorf("search: field %q has invalid op %q", name, op)
			}
		}
		normalized[name] = spec
	}
	return normalized, nil
}

func buildCondition(schema map[string]FieldSpec, filter Filter) (core.DbCondition, error) {
	field := strings.ToLower(strings.TrimSpace(filter.Field))
	spec, ok := schema[field]
	if !ok {
		return nil, fmt.Errorf("search: unknown field %q", filter.Field)
	}
	op := strings.ToLower(strings.TrimSpace(filter.Op))
	if op == "" {
		op = "eq"
	}
	if !validOp(op) {
		return nil, fmt.Errorf("search: unknown op %q", filter.Op)
	}
	if !opAllowed(spec, op) {
		return nil, fmt.Errorf("search: field %q does not allow op %q", filter.Field, op)
	}

	switch spec.Type {
	case String:
		return buildString(spec, filter, op)
	case Int:
		return buildInt(spec, filter, op)
	case Float:
		return buildFloat(spec, filter, op)
	case Time:
		return buildTime(spec, filter, op)
	default:
		return nil, fmt.Errorf("search: unsupported field type")
	}
}

func buildString(spec FieldSpec, filter Filter, op string) (core.DbCondition, error) {
	if op == "between" {
		from, err := toText(filter.From)
		if err != nil {
			return nil, fmt.Errorf("search: field %q from: %w", filter.Field, err)
		}
		to, err := toText(filter.To)
		if err != nil {
			return nil, fmt.Errorf("search: field %q to: %w", filter.Field, err)
		}
		rangeCond := condition.NewRange[string](spec.Column)
		rangeCond.Min = &from
		rangeCond.Max = &to
		return rangeCond, nil
	}

	values, err := stringValues(filter, op)
	if err != nil {
		return nil, fmt.Errorf("search: field %q: %w", filter.Field, err)
	}
	expire := condition.NewExpire[string](spec.Column)
	expire.Expir = op
	expire.Value = values
	return expire, nil
}

func buildInt(spec FieldSpec, filter Filter, op string) (core.DbCondition, error) {
	if op == "between" {
		from, err := toInt64(filter.From)
		if err != nil {
			return nil, fmt.Errorf("search: field %q from: %w", filter.Field, err)
		}
		to, err := toInt64(filter.To)
		if err != nil {
			return nil, fmt.Errorf("search: field %q to: %w", filter.Field, err)
		}
		rangeCond := condition.NewRange[int64](spec.Column)
		rangeCond.Min = &from
		rangeCond.Max = &to
		return rangeCond, nil
	}

	values, err := intValues(filter, op)
	if err != nil {
		return nil, fmt.Errorf("search: field %q: %w", filter.Field, err)
	}
	expire := condition.NewExpire[int64](spec.Column)
	expire.Expir = op
	expire.Value = values
	return expire, nil
}

func buildFloat(spec FieldSpec, filter Filter, op string) (core.DbCondition, error) {
	if op == "between" {
		from, err := toFloat64(filter.From)
		if err != nil {
			return nil, fmt.Errorf("search: field %q from: %w", filter.Field, err)
		}
		to, err := toFloat64(filter.To)
		if err != nil {
			return nil, fmt.Errorf("search: field %q to: %w", filter.Field, err)
		}
		rangeCond := condition.NewRange[float64](spec.Column)
		rangeCond.Min = &from
		rangeCond.Max = &to
		return rangeCond, nil
	}

	values, err := floatValues(filter, op)
	if err != nil {
		return nil, fmt.Errorf("search: field %q: %w", filter.Field, err)
	}
	expire := condition.NewExpire[float64](spec.Column)
	expire.Expir = op
	expire.Value = values
	return expire, nil
}

func buildTime(spec FieldSpec, filter Filter, op string) (core.DbCondition, error) {
	if op == "between" {
		from, err := toTime(filter.From)
		if err != nil {
			return nil, fmt.Errorf("search: field %q from: %w", filter.Field, err)
		}
		to, err := toTime(filter.To)
		if err != nil {
			return nil, fmt.Errorf("search: field %q to: %w", filter.Field, err)
		}
		rangeCond := condition.NewRangeTime(spec.Column)
		rangeCond.Min = &from
		rangeCond.Max = &to
		return rangeCond, nil
	}

	values, err := timeValues(filter, op)
	if err != nil {
		return nil, fmt.Errorf("search: field %q: %w", filter.Field, err)
	}
	expire := condition.NewExpireTime(spec.Column)
	expire.Expir = op
	expire.Value = values
	return expire, nil
}

func stringValues(filter Filter, op string) ([]string, error) {
	raw, err := rawValues(filter, op)
	if err != nil {
		return nil, err
	}
	values := make([]string, 0, len(raw))
	for _, value := range raw {
		text, err := toText(value)
		if err != nil {
			return nil, err
		}
		values = append(values, text)
	}
	return values, nil
}

func intValues(filter Filter, op string) ([]int64, error) {
	raw, err := rawValues(filter, op)
	if err != nil {
		return nil, err
	}
	values := make([]int64, 0, len(raw))
	for _, value := range raw {
		number, err := toInt64(value)
		if err != nil {
			return nil, err
		}
		values = append(values, number)
	}
	return values, nil
}

func floatValues(filter Filter, op string) ([]float64, error) {
	raw, err := rawValues(filter, op)
	if err != nil {
		return nil, err
	}
	values := make([]float64, 0, len(raw))
	for _, value := range raw {
		number, err := toFloat64(value)
		if err != nil {
			return nil, err
		}
		values = append(values, number)
	}
	return values, nil
}

func timeValues(filter Filter, op string) ([]time.Time, error) {
	raw, err := rawValues(filter, op)
	if err != nil {
		return nil, err
	}
	values := make([]time.Time, 0, len(raw))
	for _, value := range raw {
		moment, err := toTime(value)
		if err != nil {
			return nil, err
		}
		values = append(values, moment)
	}
	return values, nil
}

// rawValues 取出 value/values; in 必须有多个值, 其它操作符必须有单值
func rawValues(filter Filter, op string) ([]any, error) {
	values := append([]any(nil), filter.Values...)
	if len(values) == 0 && filter.Value != nil {
		switch list := filter.Value.(type) {
		case []any:
			values = append(values, list...)
		case []string:
			for _, item := range list {
				values = append(values, item)
			}
		default:
			values = append(values, filter.Value)
		}
	}
	if op == "in" || op == "between" {
		if len(values) == 0 {
			return nil, fmt.Errorf("op %s requires values", op)
		}
		return values, nil
	}
	if len(values) != 1 {
		return nil, fmt.Errorf("op %s requires exactly one value", op)
	}
	return values, nil
}

func toText(value any) (string, error) {
	if value == nil {
		return "", fmt.Errorf("value is nil")
	}
	switch item := value.(type) {
	case string:
		if item == "" {
			return "", fmt.Errorf("value is empty")
		}
		return item, nil
	case []byte:
		return string(item), nil
	default:
		return fmt.Sprint(value), nil
	}
}

func toInt64(value any) (int64, error) {
	switch item := value.(type) {
	case int:
		return int64(item), nil
	case int8:
		return int64(item), nil
	case int16:
		return int64(item), nil
	case int32:
		return int64(item), nil
	case int64:
		return item, nil
	case uint:
		return int64(item), nil
	case uint8:
		return int64(item), nil
	case uint16:
		return int64(item), nil
	case uint32:
		return int64(item), nil
	case uint64:
		return int64(item), nil
	case float64:
		if item != math.Trunc(item) {
			return 0, fmt.Errorf("value %v is not an integer", value)
		}
		return int64(item), nil
	case float32:
		if float64(item) != math.Trunc(float64(item)) {
			return 0, fmt.Errorf("value %v is not an integer", value)
		}
		return int64(item), nil
	case json.Number:
		return item.Int64()
	case string:
		return strconv.ParseInt(strings.TrimSpace(item), 10, 64)
	default:
		return 0, fmt.Errorf("value %v is not an integer", value)
	}
}

func toFloat64(value any) (float64, error) {
	switch item := value.(type) {
	case float64:
		return item, nil
	case float32:
		return float64(item), nil
	case int:
		return float64(item), nil
	case int64:
		return float64(item), nil
	case json.Number:
		return item.Float64()
	case string:
		return strconv.ParseFloat(strings.TrimSpace(item), 64)
	default:
		number, err := toInt64(value)
		if err != nil {
			return 0, fmt.Errorf("value %v is not a number", value)
		}
		return float64(number), nil
	}
}

func toTime(value any) (time.Time, error) {
	if moment, ok := value.(time.Time); ok {
		return moment, nil
	}
	text, err := toText(value)
	if err != nil {
		return time.Time{}, err
	}
	text = strings.TrimSpace(text)
	layouts := []string{
		"2006-01-02 15:04:05",
		"2006-01-02",
		time.RFC3339,
		"2006-01-02T15:04:05",
	}
	for _, layout := range layouts {
		if parsed, err := time.ParseInLocation(layout, text, time.Local); err == nil {
			return parsed, nil
		}
	}
	return time.Time{}, fmt.Errorf("invalid time %q", text)
}

func validOp(op string) bool {
	switch op {
	case "eq", "ne", "in", "like", "left_like", "right_like", "gt", "gte", "lt", "lte", "between":
		return true
	default:
		return false
	}
}

func opAllowed(spec FieldSpec, op string) bool {
	if !typeAllows(spec.Type, op) {
		return false
	}
	allowed := spec.Ops
	if len(allowed) == 0 {
		allowed = defaultOps(spec.Type)
	}
	for _, item := range allowed {
		if strings.EqualFold(strings.TrimSpace(item), op) {
			return true
		}
	}
	return false
}

func typeAllows(fieldType FieldType, op string) bool {
	switch fieldType {
	case String:
		return true
	case Int, Float:
		switch op {
		case "eq", "ne", "in", "gt", "gte", "lt", "lte", "between":
			return true
		}
	case Time:
		switch op {
		case "eq", "ne", "gt", "gte", "lt", "lte", "between":
			return true
		}
	}
	return false
}

func defaultOps(fieldType FieldType) []string {
	switch fieldType {
	case String:
		return []string{"eq", "ne", "in", "like", "left_like", "right_like", "gt", "gte", "lt", "lte", "between"}
	case Int, Float:
		return []string{"eq", "ne", "in", "gt", "gte", "lt", "lte", "between"}
	case Time:
		return []string{"eq", "ne", "gt", "gte", "lt", "lte", "between"}
	default:
		return nil
	}
}
