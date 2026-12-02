// +----------------------------------------------------------------------
// | darkerjoe [ TheNightGaveMeBlackEyes,ButIUseThemToSearchForLight ]
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Author: darkerjoe <gzxuchao@163.com>
// +----------------------------------------------------------------------
// | Description: ORM 结构体元数据
// +----------------------------------------------------------------------
package orm

import (
	"fmt"
	"reflect"
	"regexp"
	"strconv"
	"strings"
	"time"
)

var tableNamePattern = regexp.MustCompile(`^[A-Za-z0-9_]+$`)

// fieldMeta 字段元数据
type fieldMeta struct {
	column  string
	index   []int
	typ     reflect.Type
	pk      bool
	auto    bool
	created bool
	updated bool
}

// meta 模型元数据
type meta struct {
	table    string
	fields   []*fieldMeta
	byColumn map[string]*fieldMeta
	pk       *fieldMeta
	created  *fieldMeta
	updated  *fieldMeta
}

// newMeta 解析结构体标签
func newMeta[T any](table string) (*meta, error) {
	if !tableNamePattern.MatchString(table) {
		return nil, fmt.Errorf("orm: invalid table name %q", table)
	}
	typ := reflect.TypeOf((*T)(nil)).Elem()
	for typ.Kind() == reflect.Ptr {
		typ = typ.Elem()
	}
	if typ.Kind() != reflect.Struct {
		return nil, fmt.Errorf("orm: model must be a struct, got %s", typ)
	}

	m := &meta{
		table:    table,
		byColumn: make(map[string]*fieldMeta),
	}
	if err := m.collect(typ, nil); err != nil {
		return nil, err
	}
	if len(m.fields) == 0 {
		return nil, fmt.Errorf("orm: model %s has no db fields", typ)
	}
	if m.pk == nil {
		return nil, fmt.Errorf("orm: model %s has no primary key", typ)
	}
	if m.pk.auto && !isIntKind(m.pk.typ.Kind()) {
		return nil, fmt.Errorf("orm: auto primary key %s must be integer", m.pk.column)
	}
	if m.created != nil && m.created.typ != reflect.TypeOf(time.Time{}) {
		return nil, fmt.Errorf("orm: created field %s must be time.Time", m.created.column)
	}
	if m.updated != nil && m.updated.typ != reflect.TypeOf(time.Time{}) {
		return nil, fmt.Errorf("orm: updated field %s must be time.Time", m.updated.column)
	}
	return m, nil
}

func (m *meta) collect(typ reflect.Type, prefix []int) error {
	for i := 0; i < typ.NumField(); i++ {
		field := typ.Field(i)
		if field.PkgPath != "" {
			continue // 非导出字段
		}
		tag := field.Tag.Get("db")
		if field.Anonymous && (tag == "" || tag == "-") {
			embedded := field.Type
			if embedded.Kind() == reflect.Ptr {
				embedded = embedded.Elem()
			}
			if embedded.Kind() == reflect.Struct {
				if err := m.collect(embedded, append(prefix, i)); err != nil {
					return err
				}
				continue
			}
		}
		if tag == "-" {
			continue
		}
		if tag == "" {
			return fmt.Errorf("orm: field %s.%s missing db tag", typ, field.Name)
		}
		column := strings.TrimSpace(tag)
		if column == "" {
			return fmt.Errorf("orm: field %s.%s has empty db tag", typ, field.Name)
		}
		if _, exists := m.byColumn[column]; exists {
			return fmt.Errorf("orm: duplicate db column %q", column)
		}
		meta := &fieldMeta{
			column:  column,
			index:   append(append([]int(nil), prefix...), i),
			typ:     field.Type,
			pk:      boolTag(field.Tag.Get("pk")),
			auto:    boolTag(field.Tag.Get("auto")),
			created: boolTag(field.Tag.Get("created")),
			updated: boolTag(field.Tag.Get("updated")),
		}
		m.fields = append(m.fields, meta)
		m.byColumn[column] = meta
		if meta.pk {
			if m.pk != nil {
				return fmt.Errorf("orm: multiple primary keys (%s, %s)", m.pk.column, column)
			}
			m.pk = meta
		}
		if meta.created {
			m.created = meta
		}
		if meta.updated {
			m.updated = meta
		}
	}
	return nil
}

func boolTag(value string) bool {
	parsed, _ := strconv.ParseBool(strings.TrimSpace(value))
	return parsed
}

func isIntKind(kind reflect.Kind) bool {
	switch kind {
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64,
		reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
		return true
	}
	return false
}
