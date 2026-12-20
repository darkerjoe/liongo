// +----------------------------------------------------------------------
// | darkerjoe [ TheNightGaveMeBlackEyes,ButIUseThemToSearchForLight ]
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Author: darkerjoe <xujoehall@gmail.com> | <gzxuchao@163.com>
// +----------------------------------------------------------------------
// | Description: ORM 级联保存(支持点号多层关系, 事务内执行)
// +----------------------------------------------------------------------

package orm

import (
	"context"
	"fmt"
	"reflect"
	"strings"

	"github.com/darkerjoe/liongo/v8/core"
)

// SaveCascade 在事务中保存实体及其指定关系
// relations 支持点号多层, 如 "Posts.Tags"; 已有记录按主键更新.
func (r *Repository[T]) SaveCascade(ctx context.Context, entity *T, relations ...string) error {
	if len(relations) == 0 {
		return r.Save(ctx, entity)
	}
	if entity == nil {
		return fmt.Errorf("orm: entity is nil")
	}
	tree, err := parseRelationTree(relations)
	if err != nil {
		return err
	}
	return r.db.Transaction(func(tx core.Db) error {
		if ctx != nil {
			tx = tx.SetContext(ctx)
		}
		engine := &cascadeEngine{ctx: ctx, db: tx}
		return engine.save(r.meta, r.table, reflect.ValueOf(entity).Elem(), tree, false)
	})
}

// CreateCascade 在事务中强制新增实体及其关系
// 根记录与 hasOne/hasMany/manyToMany 目标一律 Insert, 适用于字符串主键的新记录;
// belongsTo 目标主键非零时只做关联, 不会覆盖已有目标.
func (r *Repository[T]) CreateCascade(ctx context.Context, entity *T, relations ...string) error {
	if entity == nil {
		return fmt.Errorf("orm: entity is nil")
	}
	tree, err := parseRelationTree(relations)
	if err != nil {
		return err
	}
	return r.db.Transaction(func(tx core.Db) error {
		if ctx != nil {
			tx = tx.SetContext(ctx)
		}
		engine := &cascadeEngine{ctx: ctx, db: tx}
		return engine.save(r.meta, r.table, reflect.ValueOf(entity).Elem(), tree, true)
	})
}

// relationTree 关系树: name -> 子关系
type relationTree map[string]relationTree

func parseRelationTree(relations []string) (relationTree, error) {
	tree := make(relationTree)
	for _, path := range relations {
		path = strings.TrimSpace(path)
		if path == "" {
			continue
		}
		current := tree
		for _, part := range strings.Split(path, ".") {
			part = strings.TrimSpace(part)
			if part == "" {
				return nil, fmt.Errorf("orm: invalid relation path %q", path)
			}
			next, ok := current[part]
			if !ok {
				next = make(relationTree)
				current[part] = next
			}
			current = next
		}
	}
	if len(tree) == 0 {
		return nil, fmt.Errorf("orm: relations cannot be empty")
	}
	return tree, nil
}

type cascadeEngine struct {
	ctx context.Context
	db  core.Db
}

func (e *cascadeEngine) save(
	m *meta,
	table string,
	entity reflect.Value,
	tree relationTree,
	forceCreate bool,
) error {
	// 1. belongsTo 先保存目标, 再把目标主键写入本地外键
	for name, subtree := range tree {
		relation, ok := m.relation(name)
		if !ok {
			return fmt.Errorf("orm: relation %q not found", name)
		}
		if relation.kind != "belongsTo" {
			continue
		}
		if err := e.saveBelongsToTarget(m, relation, entity, subtree, forceCreate); err != nil {
			return err
		}
	}

	// 2. 保存当前实体
	pk, err := e.saveRow(m, table, entity, forceCreate)
	if err != nil {
		return err
	}

	// 3. 递归保存 hasOne/hasMany/manyToMany
	for name, subtree := range tree {
		relation, _ := m.relation(name)
		switch relation.kind {
		case "hasOne", "hasMany":
			if err := e.saveChildren(m, relation, entity, pk, subtree, forceCreate); err != nil {
				return err
			}
		case "manyToMany":
			if err := e.saveManyToMany(m, relation, entity, pk, subtree, forceCreate); err != nil {
				return err
			}
		}
	}
	return nil
}

func (e *cascadeEngine) saveBelongsToTarget(
	m *meta,
	relation *relationMeta,
	entity reflect.Value,
	subtree relationTree,
	forceCreate bool,
) error {
	target, ok, err := relationTarget(entity, relation)
	if err != nil || !ok {
		return err
	}
	targetMeta, err := newMetaFor(relation.target, relation.table)
	if err != nil {
		return err
	}

	pk, exists := pkOf(target, targetMeta)
	if !exists {
		if err := e.save(targetMeta, targetMeta.table, target, subtree, forceCreate); err != nil {
			return err
		}
		pk, exists = pkOf(target, targetMeta)
		if !exists {
			return fmt.Errorf("orm: belongsTo %s target has no primary key", relation.name)
		}
	}
	return setColumnValue(entity, m, relation.foreignKey, pk)
}

func (e *cascadeEngine) saveChildren(
	m *meta,
	relation *relationMeta,
	entity reflect.Value,
	pk any,
	subtree relationTree,
	forceCreate bool,
) error {
	targetMeta, err := newMetaFor(relation.target, relation.table)
	if err != nil {
		return err
	}
	if _, ok := targetMeta.byColumn[relation.foreignKey]; !ok {
		return fmt.Errorf("orm: relation %s target column %q not found", relation.name, relation.foreignKey)
	}
	children, err := relationChildren(entity, relation)
	if err != nil {
		return err
	}
	if forceCreate && len(subtree) == 0 {
		return e.batchCreateChildren(targetMeta, relation, children, pk)
	}
	for _, child := range children {
		if err := setColumnValue(child, targetMeta, relation.foreignKey, pk); err != nil {
			return err
		}
		if err := e.save(targetMeta, targetMeta.table, child, subtree, forceCreate); err != nil {
			return err
		}
	}
	return nil
}

// batchCreateChildren 批量插入无嵌套子关系的子记录
func (e *cascadeEngine) batchCreateChildren(
	targetMeta *meta,
	relation *relationMeta,
	children []reflect.Value,
	pk any,
) error {
	if len(children) == 0 {
		return nil
	}
	rows := make([]map[string]any, 0, len(children))
	for _, child := range children {
		if err := setColumnValue(child, targetMeta, relation.foreignKey, pk); err != nil {
			return err
		}
		data, err := targetMeta.toMapValue(child, false)
		if err != nil {
			return err
		}
		rows = append(rows, data)
	}
	ids, err := e.db.Table(targetMeta.table).Inserts(rows)
	if err != nil {
		return err
	}
	if targetMeta.pk.auto && len(ids) == len(children) {
		for i, id := range ids {
			target, err := fieldByIndex(children[i], targetMeta.pk.index)
			if err != nil {
				return err
			}
			if err := assignValue(target, id); err != nil {
				return err
			}
		}
	}
	return nil
}

func (e *cascadeEngine) saveManyToMany(
	m *meta,
	relation *relationMeta,
	entity reflect.Value,
	pk any,
	subtree relationTree,
	forceCreate bool,
) error {
	targetMeta, err := newMetaFor(relation.target, relation.table)
	if err != nil {
		return err
	}
	children, err := relationChildren(entity, relation)
	if err != nil {
		return err
	}

	relatedKeys := make([]any, 0, len(children))
	for _, child := range children {
		_, exists := pkOf(child, targetMeta)
		if forceCreate || !exists {
			if err := e.save(targetMeta, targetMeta.table, child, subtree, forceCreate); err != nil {
				return err
			}
		} else if len(subtree) > 0 {
			if err := e.save(targetMeta, targetMeta.table, child, subtree, false); err != nil {
				return err
			}
		}
		childPk, exists := pkOf(child, targetMeta)
		if !exists {
			return fmt.Errorf("orm: manyToMany %s target has no primary key", relation.name)
		}
		relatedKeys = append(relatedKeys, childPk)
	}

	if _, err := e.db.Table(relation.joinTable).
		Where(map[string]any{relation.joinLocal: pk}).
		Delete(nil); err != nil {
		return err
	}
	for _, related := range relatedKeys {
		if _, err := e.db.Table(relation.joinTable).Insert(map[string]any{
			relation.joinLocal:   pk,
			relation.joinRelated: related,
		}); err != nil {
			return err
		}
	}
	return nil
}

// saveRow 新增或更新一行, 返回主键
func (e *cascadeEngine) saveRow(
	m *meta,
	table string,
	entity reflect.Value,
	forceCreate bool,
) (any, error) {
	pk, exists := pkOf(entity, m)
	isCreate := forceCreate || !exists
	data, err := m.toMapValue(entity, !isCreate)
	if err != nil {
		return nil, err
	}

	if isCreate {
		result, err := e.db.Table(table).Insert(data)
		if err != nil {
			return nil, err
		}
		if m.pk.auto {
			id, err := result.LastInsertId()
			if err != nil {
				return nil, err
			}
			target, err := fieldByIndex(entity, m.pk.index)
			if err != nil {
				return nil, err
			}
			if err := assignValue(target, id); err != nil {
				return nil, err
			}
			pk, _ = pkOf(entity, m)
		}
	} else {
		delete(data, m.pk.column)
		result, err := e.db.Table(table).Where(map[string]any{m.pk.column: pk}).Update(data)
		if err != nil {
			return nil, err
		}
		if affected, _ := result.RowsAffected(); affected == 0 {
			return nil, fmt.Errorf("orm: update affected 0 rows for %s", table)
		}
	}
	return pk, nil
}

// pkOf 读取实体主键, 零值视为不存在
func pkOf(entity reflect.Value, m *meta) (any, bool) {
	field, err := fieldByIndex(entity, m.pk.index)
	if err != nil || isZeroValue(field) {
		return nil, false
	}
	return field.Interface(), true
}

// relationTarget 读取 belongsTo 关系目标
func relationTarget(entity reflect.Value, relation *relationMeta) (reflect.Value, bool, error) {
	field, err := fieldByIndex(entity, relation.index)
	if err != nil {
		return reflect.Value{}, false, err
	}
	if field.Kind() == reflect.Ptr {
		if field.IsNil() {
			return reflect.Value{}, false, nil
		}
		return field.Elem(), true, nil
	}
	return field, true, nil
}

// relationChildren 读取 hasOne/hasMany/manyToMany 目标集合
func relationChildren(entity reflect.Value, relation *relationMeta) ([]reflect.Value, error) {
	field, err := fieldByIndex(entity, relation.index)
	if err != nil {
		return nil, err
	}
	if relation.kind == "hasOne" {
		if field.Kind() == reflect.Ptr {
			if field.IsNil() {
				return nil, nil
			}
			return []reflect.Value{field.Elem()}, nil
		}
		if isZeroValue(field) {
			return nil, nil
		}
		return []reflect.Value{field}, nil
	}

	children := make([]reflect.Value, 0, field.Len())
	for i := 0; i < field.Len(); i++ {
		child := field.Index(i)
		if child.Kind() == reflect.Ptr {
			if child.IsNil() {
				continue
			}
			child = child.Elem()
		}
		children = append(children, child)
	}
	return children, nil
}

// setColumnValue 按列名写入字段值
func setColumnValue(entity reflect.Value, m *meta, column string, value any) error {
	field := m.byColumn[column]
	if field == nil {
		return fmt.Errorf("orm: column %q not found", column)
	}
	target, err := fieldByIndex(entity, field.index)
	if err != nil {
		return err
	}
	return assignValue(target, value)
}
