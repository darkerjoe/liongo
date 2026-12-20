// +----------------------------------------------------------------------
// | darkerjoe [ TheNightGaveMeBlackEyes,ButIUseThemToSearchForLight ]
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Author: darkerjoe <xujoehall@gmail.com> | <gzxuchao@163.com>
// +----------------------------------------------------------------------
// | Description: ORM 仓储(CRUD + 软删除 + 级联保存)
// +----------------------------------------------------------------------

package orm

import (
	"context"
	"fmt"
	"reflect"
	"sync"
	"time"

	"github.com/darkerjoe/liongo/v8/core"
)

// Repository 模型仓储
// 底层 Db 若实现 Clone() core.Db, 每次操作使用独立副本(共享连接池), 无锁并发;
// 否则退化为单仓储串行执行。
type Repository[T any] struct {
	db     core.Db
	cloner interface{ Clone() core.Db }
	table  string
	meta   *meta
	mu     sync.Mutex
}

// New 创建仓储; table 为完整表名(不含前缀)
func New[T any](db core.Db, table string) (*Repository[T], error) {
	if db == nil {
		return nil, fmt.Errorf("orm: db is nil")
	}
	m, err := newMeta[T](table)
	if err != nil {
		return nil, err
	}
	repo := &Repository[T]{db: db, table: table, meta: m}
	if cloner, ok := db.(interface{ Clone() core.Db }); ok {
		repo.cloner = cloner
	}
	return repo, nil
}

// Table 返回表名
func (r *Repository[T]) Table() string { return r.table }

// connection 获取本次操作使用的 Db
func (r *Repository[T]) connection() (core.Db, func()) {
	if r.cloner != nil {
		return r.cloner.Clone(), func() {}
	}
	r.mu.Lock()
	return r.db, r.mu.Unlock
}

// Create 新增一条记录, 自增主键回写实体
func (r *Repository[T]) Create(ctx context.Context, entity *T) error {
	db, release := r.connection()
	defer release()

	data, err := r.meta.toMap(entity, false)
	if err != nil {
		return err
	}
	db = db.Table(r.table)
	if ctx != nil {
		db = db.SetContext(ctx)
	}
	result, err := db.Insert(data)
	if err != nil {
		return err
	}
	if r.meta.pk.auto {
		id, err := result.LastInsertId()
		if err != nil {
			return err
		}
		return r.setField(entity, r.meta.pk, id)
	}
	return nil
}

// InsertBatch 批量新增, 返回自增主键
func (r *Repository[T]) InsertBatch(ctx context.Context, entities []*T) ([]int64, error) {
	db, release := r.connection()
	defer release()

	rows := make([]map[string]any, 0, len(entities))
	for _, entity := range entities {
		data, err := r.meta.toMap(entity, false)
		if err != nil {
			return nil, err
		}
		rows = append(rows, data)
	}
	db = db.Table(r.table)
	if ctx != nil {
		db = db.SetContext(ctx)
	}
	ids, err := db.Inserts(rows)
	if err != nil {
		return nil, err
	}
	if r.meta.pk.auto && len(ids) == len(entities) {
		for i, id := range ids {
			if err := r.setField(entities[i], r.meta.pk, id); err != nil {
				return nil, err
			}
		}
	}
	return ids, nil
}

// Update 按主键更新记录
func (r *Repository[T]) Update(ctx context.Context, entity *T) (int64, error) {
	db, release := r.connection()
	defer release()

	pk, err := r.pkValue(entity)
	if err != nil {
		return 0, err
	}
	data, err := r.meta.toMap(entity, true)
	if err != nil {
		return 0, err
	}
	delete(data, r.meta.pk.column)

	db = db.Table(r.table)
	if ctx != nil {
		db = db.SetContext(ctx)
	}
	result, err := db.Where(map[string]any{r.meta.pk.column: pk}).Update(data)
	if err != nil {
		return 0, err
	}
	return result.RowsAffected()
}

// Save 主键为零值时新增, 否则更新
func (r *Repository[T]) Save(ctx context.Context, entity *T) error {
	value, err := r.pkValue(entity)
	if err == ErrZeroPrimaryKey {
		return r.Create(ctx, entity)
	}
	if err != nil {
		return err
	}
	if isZeroAny(value) {
		return r.Create(ctx, entity)
	}
	_, err = r.Update(ctx, entity)
	return err
}

// Delete 按主键删除; 有软删除字段时写入 deleted_at
func (r *Repository[T]) Delete(ctx context.Context, id any) (int64, error) {
	db, release := r.connection()
	defer release()

	db = db.Table(r.table)
	if ctx != nil {
		db = db.SetContext(ctx)
	}
	if r.meta.soft != nil {
		now := time.Now()
		data := map[string]any{r.meta.soft.column: now}
		if r.meta.updated != nil {
			data[r.meta.updated.column] = now
		}
		result, err := db.Where(map[string]any{r.meta.pk.column: id}).Update(data)
		if err != nil {
			return 0, err
		}
		return result.RowsAffected()
	}
	result, err := db.Where(map[string]any{r.meta.pk.column: id}).Delete(nil)
	if err != nil {
		return 0, err
	}
	return result.RowsAffected()
}

// Find 按主键查询, 不存在返回 ErrNotFound
func (r *Repository[T]) Find(ctx context.Context, id any) (*T, error) {
	return r.Query().Where(r.meta.pk.column, id).First(ctx)
}

// ErrZeroPrimaryKey 主键为空
var ErrZeroPrimaryKey = fmt.Errorf("orm: primary key is zero")

func (r *Repository[T]) pkValue(entity *T) (any, error) {
	value, err := r.fieldValue(entity, r.meta.pk)
	if err != nil {
		return nil, err
	}
	if isZeroValue(value) {
		return nil, ErrZeroPrimaryKey
	}
	return value.Interface(), nil
}

func (r *Repository[T]) fieldValue(entity *T, field *fieldMeta) (reflect.Value, error) {
	if entity == nil {
		return reflect.Value{}, fmt.Errorf("orm: entity is nil")
	}
	value := reflect.ValueOf(entity).Elem()
	return fieldByIndex(value, field.index)
}

func (r *Repository[T]) setField(entity *T, field *fieldMeta, value any) error {
	target, err := r.fieldValue(entity, field)
	if err != nil {
		return err
	}
	return assignValue(target, value)
}

func isZeroAny(value any) bool {
	if value == nil {
		return true
	}
	return isZeroValue(reflect.ValueOf(value))
}
