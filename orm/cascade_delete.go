// +----------------------------------------------------------------------
// | darkerjoe [ TheNightGaveMeBlackEyes,ButIUseThemToSearchForLight ]
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Author: darkerjoe <xujoehall@gmail.com> | <gzxuchao@163.com>
// +----------------------------------------------------------------------
// | Description: ORM 级联删除与关联解绑
// +----------------------------------------------------------------------

package orm

import (
	"context"
	"fmt"
	"reflect"
	"strings"
	"time"

	"github.com/darkerjoe/liongo/v8/core"
)

// DeleteCascade 在事务中删除实体及指定关系
// belongsTo 不允许出现在 relations 中; hasOne/hasMany 删除子记录(软删除模型写 deleted_at);
// manyToMany 只删除关联表记录; 父记录最后删除.
func (r *Repository[T]) DeleteCascade(ctx context.Context, id any, relations ...string) error {
	if len(relations) == 0 {
		_, err := r.Delete(ctx, id)
		return err
	}
	return r.db.Transaction(func(tx core.Db) error {
		if ctx != nil {
			tx = tx.SetContext(ctx)
		}
		for _, name := range relations {
			if strings.Contains(name, ".") {
				return fmt.Errorf("orm: DeleteCascade does not support nested relation %q", name)
			}
			relation, ok := r.meta.relation(name)
			if !ok {
				return fmt.Errorf("orm: relation %q not found", name)
			}
			if err := r.deleteRelation(tx, relation, id); err != nil {
				return err
			}
		}
		return r.deleteParent(tx, id)
	})
}

// Unbind 解除关联但不删除任何记录
// hasOne/hasMany 将子记录外键置零; manyToMany 清空关联表; belongsTo 不允许.
func (r *Repository[T]) Unbind(ctx context.Context, id any, relations ...string) error {
	if len(relations) == 0 {
		return fmt.Errorf("orm: Unbind requires at least one relation")
	}
	return r.db.Transaction(func(tx core.Db) error {
		if ctx != nil {
			tx = tx.SetContext(ctx)
		}
		exists, err := tx.Table(r.table).
			Where(map[string]any{r.meta.pk.column: id}).
			Count()
		if err != nil {
			return err
		}
		if exists == 0 {
			return ErrNotFound
		}
		for _, name := range relations {
			if strings.Contains(name, ".") {
				return fmt.Errorf("orm: Unbind does not support nested relation %q", name)
			}
			relation, ok := r.meta.relation(name)
			if !ok {
				return fmt.Errorf("orm: relation %q not found", name)
			}
			if err := r.unbindRelation(tx, relation, id); err != nil {
				return err
			}
		}
		return nil
	})
}

func (r *Repository[T]) deleteRelation(db core.Db, relation *relationMeta, id any) error {
	switch relation.kind {
	case "belongsTo":
		return fmt.Errorf("orm: DeleteCascade does not allow belongsTo relation %q", relation.name)
	case "hasOne", "hasMany":
		targetMeta, err := newMetaFor(relation.target, relation.table)
		if err != nil {
			return err
		}
		if relation.localKey != r.meta.pk.column {
			return fmt.Errorf("orm: DeleteCascade requires localKey = primary key for %q", relation.name)
		}
		where := map[string]any{relation.foreignKey: id}
		if targetMeta.soft != nil {
			now := time.Now()
			data := map[string]any{targetMeta.soft.column: now}
			if targetMeta.updated != nil {
				data[targetMeta.updated.column] = now
			}
			query := db.Table(targetMeta.table).Where(where)
			query = query.Condition([]core.DbCondition{nullCondition{column: targetMeta.soft.column}})
			_, err := query.Update(data)
			return err
		}
		_, err = db.Table(targetMeta.table).Where(where).Delete(nil)
		return err
	case "manyToMany":
		_, err := db.Table(relation.joinTable).
			Where(map[string]any{relation.joinLocal: id}).
			Delete(nil)
		return err
	}
	return fmt.Errorf("orm: unsupported relation kind %q", relation.kind)
}

func (r *Repository[T]) deleteParent(db core.Db, id any) error {
	where := map[string]any{r.meta.pk.column: id}
	if r.meta.soft != nil {
		now := time.Now()
		data := map[string]any{r.meta.soft.column: now}
		if r.meta.updated != nil {
			data[r.meta.updated.column] = now
		}
		result, err := db.Table(r.table).Where(where).Update(data)
		if err != nil {
			return err
		}
		affected, _ := result.RowsAffected()
		if affected == 0 {
			return ErrNotFound
		}
		return nil
	}
	result, err := db.Table(r.table).Where(where).Delete(nil)
	if err != nil {
		return err
	}
	affected, _ := result.RowsAffected()
	if affected == 0 {
		return ErrNotFound
	}
	return nil
}

func (r *Repository[T]) unbindRelation(db core.Db, relation *relationMeta, id any) error {
	switch relation.kind {
	case "belongsTo":
		return fmt.Errorf("orm: Unbind does not allow belongsTo relation %q", relation.name)
	case "hasOne", "hasMany":
		targetMeta, err := newMetaFor(relation.target, relation.table)
		if err != nil {
			return err
		}
		if relation.localKey != r.meta.pk.column {
			return fmt.Errorf("orm: Unbind requires localKey = primary key for %q", relation.name)
		}
		field := targetMeta.byColumn[relation.foreignKey]
		if field == nil {
			return fmt.Errorf("orm: relation %s target column %q not found", relation.name, relation.foreignKey)
		}
		data := map[string]any{relation.foreignKey: reflect.Zero(field.typ).Interface()}
		if targetMeta.updated != nil {
			data[targetMeta.updated.column] = time.Now()
		}
		query := db.Table(targetMeta.table).
			Where(map[string]any{relation.foreignKey: id})
		if targetMeta.soft != nil {
			query = query.Condition([]core.DbCondition{nullCondition{column: targetMeta.soft.column}})
		}
		_, err = query.Update(data)
		return err
	case "manyToMany":
		_, err := db.Table(relation.joinTable).
			Where(map[string]any{relation.joinLocal: id}).
			Delete(nil)
		return err
	}
	return fmt.Errorf("orm: unsupported relation kind %q", relation.kind)
}
