// +----------------------------------------------------------------------
// | darkerjoe [ TheNightGaveMeBlackEyes,ButIUseThemToSearchForLight ]
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Author: darkerjoe <xujoehall@gmail.com> | <gzxuchao@163.com>
// +----------------------------------------------------------------------
// | Description: ORM 结构体 <-> SQL 行映射
// +----------------------------------------------------------------------

package orm

import (
	"database/sql"
	"fmt"
	"reflect"
	"strconv"
	"strings"
	"time"
)

// toMap 把结构体转换为列值 map
func (m *meta) toMap(entity any, forUpdate bool) (map[string]any, error) {
	value := reflect.ValueOf(entity)
	if value.Kind() != reflect.Ptr || value.IsNil() {
		return nil, fmt.Errorf("orm: entity must be a non-nil pointer")
	}
	return m.toMapValue(value.Elem(), forUpdate)
}

// toMapValue 把结构体值转换为列值 map
func (m *meta) toMapValue(value reflect.Value, forUpdate bool) (map[string]any, error) {
	if value.Kind() != reflect.Struct {
		return nil, fmt.Errorf("orm: entity must point to a struct")
	}

	data := make(map[string]any, len(m.fields))
	now := time.Now()
	for _, field := range m.fields {
		fieldValue, err := fieldByIndex(value, field.index)
		if err != nil {
			return nil, err
		}
		if field.created && !forUpdate {
			if isZeroValue(fieldValue) && fieldValue.CanSet() {
				fieldValue.Set(reflect.ValueOf(now))
			}
		}
		if field.updated && fieldValue.CanSet() {
			fieldValue.Set(reflect.ValueOf(now))
		}
		if field.auto && !forUpdate && isZeroValue(fieldValue) {
			continue // 自增主键交给数据库
		}
		data[field.column] = fieldValue.Interface()
	}
	return data, nil
}

// scanRows 把结果集扫描为结构体切片
func scanRows[T any](rows *sql.Rows, m *meta) ([]T, error) {
	typ := reflect.TypeOf((*T)(nil)).Elem()
	for typ.Kind() == reflect.Ptr {
		typ = typ.Elem()
	}
	values, err := scanRowsReflect(rows, m, typ)
	if err != nil {
		return nil, err
	}
	list := make([]T, 0, len(values))
	for _, value := range values {
		item, ok := value.Interface().(T)
		if !ok {
			return nil, fmt.Errorf("orm: scan type mismatch")
		}
		list = append(list, item)
	}
	return list, nil
}

// scanRowsReflect 按反射类型扫描结果集
func scanRowsReflect(rows *sql.Rows, m *meta, typ reflect.Type) ([]reflect.Value, error) {
	defer rows.Close()

	columns, err := rows.Columns()
	if err != nil {
		return nil, err
	}
	list := make([]reflect.Value, 0)
	for rows.Next() {
		item, err := scanCurrentReflect(rows, columns, m, typ)
		if err != nil {
			return nil, err
		}
		list = append(list, item)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return list, nil
}

func scanCurrentReflect(rows *sql.Rows, columns []string, m *meta, typ reflect.Type) (reflect.Value, error) {
	item := reflect.New(typ).Elem()

	holders := make([]any, len(columns))
	for i := range holders {
		var raw any
		holders[i] = &raw
	}
	if err := rows.Scan(holders...); err != nil {
		return item, err
	}
	for i, column := range columns {
		field, ok := m.byColumn[column]
		if !ok {
			continue
		}
		raw := *(holders[i].(*any))
		target, err := fieldByIndex(item, field.index)
		if err != nil {
			return item, err
		}
		if err := assignValue(target, raw); err != nil {
			return item, fmt.Errorf("orm: scan column %s: %w", column, err)
		}
	}
	return item, nil
}

// fieldByIndex 解析嵌入字段, 自动分配 nil 指针
func fieldByIndex(value reflect.Value, index []int) (reflect.Value, error) {
	for _, i := range index {
		if value.Kind() == reflect.Ptr {
			if value.IsNil() {
				if !value.CanSet() {
					return reflect.Value{}, fmt.Errorf("orm: cannot allocate embedded pointer")
				}
				value.Set(reflect.New(value.Type().Elem()))
			}
			value = value.Elem()
		}
		value = value.Field(i)
	}
	return value, nil
}

func isZeroValue(value reflect.Value) bool {
	switch value.Kind() {
	case reflect.String, reflect.Slice, reflect.Map, reflect.Array:
		return value.Len() == 0
	case reflect.Bool:
		return !value.Bool()
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		return value.Int() == 0
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
		return value.Uint() == 0
	case reflect.Float32, reflect.Float64:
		return value.Float() == 0
	case reflect.Ptr, reflect.Interface:
		return value.IsNil()
	case reflect.Struct:
		return value.IsZero()
	}
	return false
}

// assignValue 把驱动返回值写入字段
func assignValue(target reflect.Value, raw any) error {
	if !target.CanSet() {
		return nil
	}
	if raw == nil {
		target.Set(reflect.Zero(target.Type()))
		return nil
	}
	if target.Kind() == reflect.Ptr {
		element := reflect.New(target.Type().Elem())
		if err := assignValue(element.Elem(), raw); err != nil {
			return err
		}
		target.Set(element)
		return nil
	}
	if target.Type() == reflect.TypeOf(time.Time{}) {
		parsed, err := parseTimeValue(raw)
		if err != nil {
			return err
		}
		target.Set(reflect.ValueOf(parsed))
		return nil
	}

	switch target.Kind() {
	case reflect.String:
		switch v := raw.(type) {
		case []byte:
			target.SetString(string(v))
		case string:
			target.SetString(v)
		default:
			target.SetString(fmt.Sprint(v))
		}
	case reflect.Bool:
		switch v := raw.(type) {
		case bool:
			target.SetBool(v)
		case int64:
			target.SetBool(v != 0)
		case []byte:
			parsed, err := strconv.ParseBool(string(v))
			if err != nil {
				return err
			}
			target.SetBool(parsed)
		default:
			return fmt.Errorf("cannot convert %T to bool", raw)
		}
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		number, err := toInt64(raw)
		if err != nil {
			return err
		}
		target.SetInt(number)
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
		number, err := toUint64(raw)
		if err != nil {
			return err
		}
		target.SetUint(number)
	case reflect.Float32, reflect.Float64:
		number, err := toFloat64(raw)
		if err != nil {
			return err
		}
		target.SetFloat(number)
	default:
		return fmt.Errorf("unsupported field type %s", target.Type())
	}
	return nil
}

func parseTimeValue(raw any) (time.Time, error) {
	switch v := raw.(type) {
	case time.Time:
		return v, nil
	case []byte:
		return parseTimeString(string(v))
	case string:
		return parseTimeString(v)
	}
	return time.Time{}, fmt.Errorf("cannot convert %T to time.Time", raw)
}

func parseTimeString(value string) (time.Time, error) {
	layout := "2006-01-02 15:04:05"
	if strings.Contains(value, "T") {
		layout = time.RFC3339
	}
	parsed, err := time.ParseInLocation(layout, value, time.Local)
	if err == nil {
		return parsed, nil
	}
	return time.Parse(time.RFC3339, value)
}

func toInt64(raw any) (int64, error) {
	switch v := raw.(type) {
	case int64:
		return v, nil
	case int:
		return int64(v), nil
	case uint64:
		return int64(v), nil
	case float64:
		return int64(v), nil
	case bool:
		if v {
			return 1, nil
		}
		return 0, nil
	case []byte:
		return strconv.ParseInt(string(v), 10, 64)
	case string:
		return strconv.ParseInt(v, 10, 64)
	}
	return 0, fmt.Errorf("cannot convert %T to int64", raw)
}

func toUint64(raw any) (uint64, error) {
	switch v := raw.(type) {
	case uint64:
		return v, nil
	case int64:
		return uint64(v), nil
	case []byte:
		return strconv.ParseUint(string(v), 10, 64)
	case string:
		return strconv.ParseUint(v, 10, 64)
	}
	return 0, fmt.Errorf("cannot convert %T to uint64", raw)
}

func toFloat64(raw any) (float64, error) {
	switch v := raw.(type) {
	case float64:
		return v, nil
	case float32:
		return float64(v), nil
	case int64:
		return float64(v), nil
	case []byte:
		return strconv.ParseFloat(string(v), 64)
	case string:
		return strconv.ParseFloat(v, 64)
	}
	return 0, fmt.Errorf("cannot convert %T to float64", raw)
}
