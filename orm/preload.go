// +----------------------------------------------------------------------
// | darkerjoe [ TheNightGaveMeBlackEyes,ButIUseThemToSearchForLight ]
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Author: darkerjoe <xujoehall@gmail.com> | <gzxuchao@163.com>
// +----------------------------------------------------------------------
// | Description: ORM 关系预加载(支持点号嵌套, 批量 IN)
// +----------------------------------------------------------------------

package orm

import (
	"context"
	"fmt"
	"reflect"
	"strings"

	"github.com/darkerjoe/liongo/v8/core"
)

// preload 执行 With 预加载
func (q *Query[T]) preload(ctx context.Context, db core.Db, list []T) error {
	if len(q.with) == 0 {
		return nil
	}
	for _, name := range q.with {
		if err := validatePath(q.repo.meta, strings.Split(name, ".")); err != nil {
			return err
		}
	}
	if len(list) == 0 {
		return nil
	}
	base := reflect.ValueOf(list)
	rows := make([]reflect.Value, base.Len())
	for i := 0; i < base.Len(); i++ {
		rows[i] = base.Index(i)
	}
	for _, name := range q.with {
		parts := strings.Split(name, ".")
		if err := preloadPath(ctx, db, q.repo.meta, rows, parts); err != nil {
			return err
		}
	}
	return nil
}

// validatePath 校验 With 路径中的关系名, 即使结果集为空也能发现拼写错误
func validatePath(m *meta, parts []string) error {
	if len(parts) == 0 {
		return nil
	}
	name := strings.TrimSpace(parts[0])
	relation, ok := m.relation(name)
	if !ok {
		return fmt.Errorf("orm: relation %q not found", name)
	}
	if len(parts) == 1 {
		return nil
	}
	targetMeta, err := newMetaFor(relation.target, relation.table)
	if err != nil {
		return err
	}
	return validatePath(targetMeta, parts[1:])
}

// preloadPath 逐层预加载
func preloadPath(ctx context.Context, db core.Db, m *meta, rows []reflect.Value, parts []string) error {
	if len(parts) == 0 || len(rows) == 0 {
		return nil
	}
	name := strings.TrimSpace(parts[0])
	relation, ok := m.relation(name)
	if !ok {
		return fmt.Errorf("orm: relation %q not found", name)
	}
	targetMeta, err := newMetaFor(relation.target, relation.table)
	if err != nil {
		return err
	}
	_, values := collectKeys(rows, m, relation.localKey)
	if len(values) == 0 {
		return nil
	}

	switch relation.kind {
	case "belongsTo":
		_, err = loadBelongsTo(ctx, db, m, rows, targetMeta, relation, values)
	case "hasOne", "hasMany":
		_, err = loadHas(ctx, db, m, rows, targetMeta, relation, values)
	case "manyToMany":
		_, err = loadManyToMany(ctx, db, m, rows, targetMeta, relation, values)
	default:
		err = fmt.Errorf("orm: unsupported relation kind %q", relation.kind)
	}
	if err != nil {
		return err
	}
	if len(parts) > 1 {
		nested, err := relationValues(rows, relation)
		if err != nil {
			return err
		}
		return preloadPath(ctx, db, targetMeta, nested, parts[1:])
	}
	return nil
}

// relationValues 读取已写入行的关系值, 用于下一层预加载
func relationValues(rows []reflect.Value, relation *relationMeta) ([]reflect.Value, error) {
	values := make([]reflect.Value, 0)
	for _, row := range rows {
		field, err := fieldByIndex(row, relation.index)
		if err != nil {
			return nil, err
		}
		if field.Kind() == reflect.Ptr {
			if !field.IsNil() {
				values = append(values, field.Elem())
			}
			continue
		}
		if field.Kind() == reflect.Slice {
			for i := 0; i < field.Len(); i++ {
				item := field.Index(i)
				if item.Kind() == reflect.Ptr {
					if !item.IsNil() {
						values = append(values, item.Elem())
					}
					continue
				}
				values = append(values, item)
			}
			continue
		}
		if !isZeroValue(field) {
			values = append(values, field)
		}
	}
	return values, nil
}

func loadBelongsTo(
	ctx context.Context,
	db core.Db,
	sourceMeta *meta,
	rows []reflect.Value,
	targetMeta *meta,
	relation *relationMeta,
	values []any,
) ([]reflect.Value, error) {
	targetKey := relation.targetKey
	if targetKey == "" {
		targetKey = targetMeta.pk.column
	}
	targets, err := queryTargets(ctx, db, targetMeta, targetKey, values)
	if err != nil {
		return nil, err
	}
	index := make(map[string]reflect.Value, len(targets))
	for _, target := range targets {
		index[valueKey(target, targetMeta, targetKey)] = target
	}
	for i := range rows {
		key := valueKey(rows[i], sourceMeta, relation.localKey)
		if target, ok := index[key]; ok {
			if err := setRelationField(rows[i], relation, []reflect.Value{target}); err != nil {
				return nil, err
			}
		}
	}
	return targets, nil
}

func loadHas(
	ctx context.Context,
	db core.Db,
	sourceMeta *meta,
	rows []reflect.Value,
	targetMeta *meta,
	relation *relationMeta,
	values []any,
) ([]reflect.Value, error) {
	targetKey := relation.foreignKey
	if _, ok := targetMeta.byColumn[targetKey]; !ok {
		return nil, fmt.Errorf("orm: relation %s target column %q not found", relation.name, targetKey)
	}
	targets, err := queryTargets(ctx, db, targetMeta, targetKey, values)
	if err != nil {
		return nil, err
	}
	group := make(map[string][]reflect.Value)
	for _, target := range targets {
		key := valueKey(target, targetMeta, targetKey)
		group[key] = append(group[key], target)
	}
	for i := range rows {
		key := valueKey(rows[i], sourceMeta, relation.localKey)
		items := group[key]
		if relation.kind == "hasOne" && len(items) > 1 {
			items = items[:1]
		}
		if err := setRelationField(rows[i], relation, items); err != nil {
			return nil, err
		}
	}
	return targets, nil
}

func loadManyToMany(
	ctx context.Context,
	db core.Db,
	sourceMeta *meta,
	rows []reflect.Value,
	targetMeta *meta,
	relation *relationMeta,
	values []any,
) ([]reflect.Value, error) {
	joinQuery := db.Table(relation.joinTable).
		Field(relation.joinLocal + "," + relation.joinRelated).
		Condition([]core.DbCondition{inCondition{column: relation.joinLocal, values: values}})
	if ctx != nil {
		joinQuery = joinQuery.SetContext(ctx)
	}
	joinRows, err := joinQuery.Select()
	if err != nil {
		return nil, err
	}

	joined := make(map[string][]any)
	seenRelated := make(map[string]bool)
	relatedValues := make([]any, 0)
	for joinRows.Next() {
		var local, related any
		if err := joinRows.Scan(&local, &related); err != nil {
			joinRows.Close()
			return nil, err
		}
		localKey := keyString(local)
		joined[localKey] = append(joined[localKey], related)
		relatedKey := keyString(related)
		if !seenRelated[relatedKey] {
			seenRelated[relatedKey] = true
			relatedValues = append(relatedValues, related)
		}
	}
	if err := joinRows.Err(); err != nil {
		joinRows.Close()
		return nil, err
	}
	joinRows.Close()

	targetKey := relation.targetKey
	if targetKey == "" {
		targetKey = targetMeta.pk.column
	}
	targets, err := queryTargets(ctx, db, targetMeta, targetKey, relatedValues)
	if err != nil {
		return nil, err
	}
	index := make(map[string]reflect.Value, len(targets))
	for _, target := range targets {
		index[valueKey(target, targetMeta, targetKey)] = target
	}

	for i := range rows {
		localKey := valueKey(rows[i], sourceMeta, relation.localKey)
		related := joined[localKey]
		items := make([]reflect.Value, 0, len(related))
		for _, id := range related {
			if target, ok := index[keyString(id)]; ok {
				items = append(items, target)
			}
		}
		if err := setRelationField(rows[i], relation, items); err != nil {
			return nil, err
		}
	}
	return targets, nil
}

func queryTargets(
	ctx context.Context,
	db core.Db,
	targetMeta *meta,
	column string,
	values []any,
) ([]reflect.Value, error) {
	if len(values) == 0 {
		return nil, nil
	}
	conditions := []core.DbCondition{inCondition{column: column, values: values}}
	if targetMeta.soft != nil {
		conditions = append([]core.DbCondition{nullCondition{column: targetMeta.soft.column}}, conditions...)
	}
	query := db.Table(targetMeta.table).Field("*").Condition(conditions)
	if ctx != nil {
		query = query.SetContext(ctx)
	}
	rows, err := query.Select()
	if err != nil {
		return nil, err
	}
	return scanRowsReflect(rows, targetMeta, targetMeta.typ)
}

// collectKeys 收集去重后的本地键值
func collectKeys(rows []reflect.Value, m *meta, column string) ([]string, []any) {
	seen := make(map[string]bool)
	keys := make([]string, 0)
	values := make([]any, 0)
	for _, row := range rows {
		raw := valueAny(row, m, column)
		if raw == nil {
			continue
		}
		key := keyString(raw)
		if key == "" || seen[key] {
			continue
		}
		seen[key] = true
		keys = append(keys, key)
		values = append(values, raw)
	}
	return keys, values
}

func valueAny(row reflect.Value, m *meta, column string) any {
	field, ok := m.byColumn[column]
	if !ok {
		return nil
	}
	target, err := fieldByIndex(row, field.index)
	if err != nil {
		return nil
	}
	return target.Interface()
}

func valueKey(row reflect.Value, m *meta, column string) string {
	raw := valueAny(row, m, column)
	if raw == nil {
		return ""
	}
	return keyString(raw)
}

func keyString(value any) string {
	switch v := value.(type) {
	case nil:
		return ""
	case []byte:
		return string(v)
	case string:
		return v
	default:
		return fmt.Sprint(v)
	}
}

// setRelationField 写入关系字段
func setRelationField(row reflect.Value, relation *relationMeta, targets []reflect.Value) error {
	field, err := fieldByIndex(row, relation.index)
	if err != nil {
		return err
	}
	if relation.slice {
		slice := reflect.MakeSlice(field.Type(), 0, len(targets))
		for _, target := range targets {
			switch field.Type().Elem().Kind() {
			case reflect.Ptr:
				pointer := reflect.New(field.Type().Elem().Elem())
				pointer.Elem().Set(target)
				slice = reflect.Append(slice, pointer)
			default:
				slice = reflect.Append(slice, target)
			}
		}
		field.Set(slice)
		return nil
	}

	if len(targets) == 0 {
		if field.Kind() == reflect.Ptr {
			field.Set(reflect.Zero(field.Type()))
		}
		return nil
	}
	if field.Kind() == reflect.Ptr {
		pointer := reflect.New(field.Type().Elem())
		pointer.Elem().Set(targets[0])
		field.Set(pointer)
		return nil
	}
	field.Set(targets[0])
	return nil
}
