// +----------------------------------------------------------------------
// | darkerjoe [ TheNightGaveMeBlackEyes,ButIUseThemToSearchForLight ]
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Author: darkerjoe <gzxuchao@163.com>
// +----------------------------------------------------------------------
// | Description: ORM 关系预加载(批量 IN, 避免 N+1)
// +----------------------------------------------------------------------
package orm

import (
	"context"
	"fmt"
	"reflect"

	"github.com/darkerjoe/liongo/core"
)

// preloadLocked 对结果集执行 With 预加载
func (q *Query[T]) preloadLocked(ctx context.Context, list []T) error {
	if len(q.with) == 0 || len(list) == 0 {
		return nil
	}
	base := reflect.ValueOf(list)
	for _, name := range q.with {
		relation, ok := q.repo.meta.relation(name)
		if !ok {
			return fmt.Errorf("orm: relation %q not found", name)
		}
		if err := q.preloadRelation(ctx, base, relation); err != nil {
			return err
		}
	}
	return nil
}

func (q *Query[T]) preloadRelation(ctx context.Context, base reflect.Value, relation *relationMeta) error {
	targetMeta, err := newMetaFor(relation.target, relation.table)
	if err != nil {
		return err
	}
	keys, values := collectKeys(base, q.repo.meta, relation.localKey)
	if len(keys) == 0 {
		return nil
	}

	switch relation.kind {
	case "belongsTo":
		targetKey := relation.targetKey
		if targetKey == "" {
			targetKey = targetMeta.pk.column
		}
		targets, err := queryTargets(ctx, q.repo.db, targetMeta, targetKey, values)
		if err != nil {
			return err
		}
		index := make(map[string]reflect.Value, len(targets))
		for _, target := range targets {
			index[valueKey(target, targetMeta, targetKey)] = target
		}
		for i := 0; i < base.Len(); i++ {
			key := valueKey(base.Index(i), q.repo.meta, relation.localKey)
			if target, ok := index[key]; ok {
				if err := setRelationField(base.Index(i), relation, []reflect.Value{target}); err != nil {
					return err
				}
			}
		}
		return nil

	case "hasOne", "hasMany":
		targetKey := relation.foreignKey
		if _, ok := targetMeta.byColumn[targetKey]; !ok {
			return fmt.Errorf("orm: relation %s target column %q not found", relation.name, targetKey)
		}
		targets, err := queryTargets(ctx, q.repo.db, targetMeta, targetKey, values)
		if err != nil {
			return err
		}
		group := make(map[string][]reflect.Value)
		for _, target := range targets {
			group[valueKey(target, targetMeta, targetKey)] = append(group[valueKey(target, targetMeta, targetKey)], target)
		}
		for i := 0; i < base.Len(); i++ {
			key := valueKey(base.Index(i), q.repo.meta, relation.localKey)
			items := group[key]
			if relation.kind == "hasOne" && len(items) > 1 {
				items = items[:1]
			}
			if err := setRelationField(base.Index(i), relation, items); err != nil {
				return err
			}
		}
		return nil

	case "manyToMany":
		grouped, err := q.loadManyToMany(ctx, targetMeta, relation, values)
		if err != nil {
			return err
		}
		for i := 0; i < base.Len(); i++ {
			key := valueKey(base.Index(i), q.repo.meta, relation.localKey)
			if err := setRelationField(base.Index(i), relation, grouped[key]); err != nil {
				return err
			}
		}
		return nil
	}
	return fmt.Errorf("orm: unsupported relation kind %q", relation.kind)
}

// loadManyToMany 查询关联表并批量加载目标记录
func (q *Query[T]) loadManyToMany(
	ctx context.Context,
	targetMeta *meta,
	relation *relationMeta,
	values []any,
) (map[string][]reflect.Value, error) {
	joinQuery := q.repo.db.Table(relation.joinTable).
		Field(relation.joinLocal + "," + relation.joinRelated).
		Condition([]core.DbCondition{inCondition{column: relation.joinLocal, values: values}})
	if ctx != nil {
		joinQuery = joinQuery.SetContext(ctx)
	}
	rows, err := joinQuery.Select()
	if err != nil {
		return nil, err
	}

	joined := make(map[string][]any)
	seenRelated := make(map[string]bool)
	relatedValues := make([]any, 0)
	for rows.Next() {
		var local, related any
		if err := rows.Scan(&local, &related); err != nil {
			rows.Close()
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
	if err := rows.Err(); err != nil {
		rows.Close()
		return nil, err
	}
	rows.Close()

	targetKey := relation.targetKey
	if targetKey == "" {
		targetKey = targetMeta.pk.column
	}
	targets, err := queryTargets(ctx, q.repo.db, targetMeta, targetKey, relatedValues)
	if err != nil {
		return nil, err
	}
	index := make(map[string]reflect.Value, len(targets))
	for _, target := range targets {
		index[valueKey(target, targetMeta, targetKey)] = target
	}

	result := make(map[string][]reflect.Value, len(joined))
	for local, related := range joined {
		items := make([]reflect.Value, 0, len(related))
		for _, id := range related {
			if target, ok := index[keyString(id)]; ok {
				items = append(items, target)
			}
		}
		result[local] = items
	}
	return result, nil
}

func queryTargets(
	ctx context.Context,
	db core.Db,
	targetMeta *meta,
	column string,
	values []any,
) ([]reflect.Value, error) {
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
func collectKeys(base reflect.Value, m *meta, column string) ([]string, []any) {
	seen := make(map[string]bool)
	keys := make([]string, 0)
	values := make([]any, 0)
	for i := 0; i < base.Len(); i++ {
		raw := valueAny(base.Index(i), m, column)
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
