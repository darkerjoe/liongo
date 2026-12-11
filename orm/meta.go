// +----------------------------------------------------------------------
// | darkerjoe [ TheNightGaveMeBlackEyes,ButIUseThemToSearchForLight ]
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Author: darkerjoe <xujoehall@gmail.com> | <gzxuchao@163.com>
// +----------------------------------------------------------------------
// | Description: ORM 结构体元数据(字段 + 关系 + 软删除)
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
	soft    bool
}

// relationMeta 关系元数据
type relationMeta struct {
	name        string
	kind        string // belongsTo | hasOne | hasMany | manyToMany
	index       []int
	slice       bool
	target      reflect.Type // 目标结构体类型
	table       string       // 目标表
	localKey    string       // 源表参与匹配的列
	targetKey   string       // 目标表参与匹配的列
	foreignKey  string       // hasMany/hasOne: 目标外键; belongsTo: 源外键
	joinTable   string
	joinLocal   string
	joinRelated string
}

// meta 模型元数据
type meta struct {
	table     string
	typ       reflect.Type
	fields    []*fieldMeta
	byColumn  map[string]*fieldMeta
	pk        *fieldMeta
	created   *fieldMeta
	updated   *fieldMeta
	soft      *fieldMeta
	relations []*relationMeta
}

// newMeta 解析结构体标签
func newMeta[T any](table string) (*meta, error) {
	typ := reflect.TypeOf((*T)(nil)).Elem()
	for typ.Kind() == reflect.Ptr {
		typ = typ.Elem()
	}
	return newMetaFor(typ, table)
}

// newMetaFor 按类型解析元数据
func newMetaFor(typ reflect.Type, table string) (*meta, error) {
	if !tableNamePattern.MatchString(table) {
		return nil, fmt.Errorf("orm: invalid table name %q", table)
	}
	if typ.Kind() != reflect.Struct {
		return nil, fmt.Errorf("orm: model must be a struct, got %s", typ)
	}

	m := &meta{
		table:    table,
		typ:      typ,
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
	if m.soft != nil && m.soft.typ != reflect.TypeOf(&time.Time{}) {
		return nil, fmt.Errorf("orm: soft field %s must be *time.Time", m.soft.column)
	}
	if err := m.validateRelations(); err != nil {
		return nil, err
	}
	return m, nil
}

func (m *meta) collect(typ reflect.Type, prefix []int) error {
	for i := 0; i < typ.NumField(); i++ {
		field := typ.Field(i)
		if field.PkgPath != "" {
			continue // 非导出字段
		}
		dbTag := field.Tag.Get("db")
		relationTag := field.Tag.Get("relation")
		if relationTag != "" {
			if dbTag != "-" {
				return fmt.Errorf("orm: relation field %s.%s must use db:\"-\"", typ, field.Name)
			}
			relation, err := m.parseRelation(field, append(append([]int(nil), prefix...), i))
			if err != nil {
				return err
			}
			m.relations = append(m.relations, relation)
			continue
		}
		if field.Anonymous && (dbTag == "" || dbTag == "-") {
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
		if dbTag == "-" {
			continue
		}
		if dbTag == "" {
			return fmt.Errorf("orm: field %s.%s missing db tag", typ, field.Name)
		}
		column := strings.TrimSpace(dbTag)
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
			soft:    boolTag(field.Tag.Get("soft")),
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
		if meta.soft {
			m.soft = meta
		}
	}
	return nil
}

func (m *meta) parseRelation(field reflect.StructField, index []int) (*relationMeta, error) {
	options := map[string]string{}
	parts := strings.Split(field.Tag.Get("relation"), ",")
	kind := strings.TrimSpace(parts[0])
	for _, part := range parts[1:] {
		kv := strings.SplitN(strings.TrimSpace(part), "=", 2)
		if len(kv) != 2 {
			return nil, fmt.Errorf("orm: relation %s has invalid option %q", field.Name, part)
		}
		options[strings.TrimSpace(kv[0])] = strings.TrimSpace(kv[1])
	}

	relation := &relationMeta{
		name:        field.Name,
		kind:        kind,
		index:       index,
		table:       options["table"],
		foreignKey:  options["foreignKey"],
		joinTable:   options["joinTable"],
		joinLocal:   options["joinLocalKey"],
		joinRelated: options["joinRelatedKey"],
		localKey:    options["localKey"],
		targetKey:   options["targetKey"],
	}
	if relation.table == "" {
		return nil, fmt.Errorf("orm: relation %s missing table=", field.Name)
	}
	if !tableNamePattern.MatchString(relation.table) {
		return nil, fmt.Errorf("orm: relation %s invalid table %q", field.Name, relation.table)
	}

	typ := field.Type
	switch kind {
	case "belongsTo", "hasOne":
		if typ.Kind() == reflect.Ptr {
			typ = typ.Elem()
		}
		if typ.Kind() != reflect.Struct {
			return nil, fmt.Errorf("orm: relation %s target must be struct or *struct", field.Name)
		}
		relation.target = typ
	case "hasMany", "manyToMany":
		if typ.Kind() != reflect.Slice {
			return nil, fmt.Errorf("orm: relation %s target must be slice", field.Name)
		}
		element := typ.Elem()
		if element.Kind() == reflect.Ptr {
			element = element.Elem()
		}
		if element.Kind() != reflect.Struct {
			return nil, fmt.Errorf("orm: relation %s slice element must be struct", field.Name)
		}
		relation.target = element
		relation.slice = true
	default:
		return nil, fmt.Errorf("orm: relation %s has unknown kind %q", field.Name, kind)
	}

	switch kind {
	case "belongsTo":
		if relation.foreignKey == "" {
			return nil, fmt.Errorf("orm: belongsTo %s missing foreignKey=", field.Name)
		}
	case "hasOne", "hasMany":
		if relation.foreignKey == "" {
			return nil, fmt.Errorf("orm: %s %s missing foreignKey=", kind, field.Name)
		}
	case "manyToMany":
		if relation.joinTable == "" || relation.joinLocal == "" || relation.joinRelated == "" {
			return nil, fmt.Errorf("orm: manyToMany %s requires joinTable=, joinLocalKey=, joinRelatedKey=", field.Name)
		}
		if !tableNamePattern.MatchString(relation.joinTable) {
			return nil, fmt.Errorf("orm: relation %s invalid join table %q", field.Name, relation.joinTable)
		}
	}
	return relation, nil
}

func (m *meta) validateRelations() error {
	for _, relation := range m.relations {
		switch relation.kind {
		case "belongsTo":
			if _, ok := m.byColumn[relation.foreignKey]; !ok {
				return fmt.Errorf("orm: belongsTo %s foreignKey %q not found", relation.name, relation.foreignKey)
			}
			if relation.localKey == "" {
				relation.localKey = relation.foreignKey
			}
		case "hasOne", "hasMany":
			if relation.localKey == "" {
				relation.localKey = m.pk.column
			}
			if _, ok := m.byColumn[relation.localKey]; !ok {
				return fmt.Errorf("orm: relation %s localKey %q not found", relation.name, relation.localKey)
			}
		case "manyToMany":
			if relation.localKey == "" {
				relation.localKey = m.pk.column
			}
			if _, ok := m.byColumn[relation.localKey]; !ok {
				return fmt.Errorf("orm: manyToMany %s localKey %q not found", relation.name, relation.localKey)
			}
		}
	}
	return nil
}

func (m *meta) relation(name string) (*relationMeta, bool) {
	for _, relation := range m.relations {
		if strings.EqualFold(relation.name, name) {
			return relation, true
		}
	}
	return nil, false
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
