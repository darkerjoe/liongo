// +----------------------------------------------------------------------
// | darkerjoe [ TheNightGaveMeBlackEyes,ButIUseThemToSearchForLight ]
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Author: darkerjoe <xujoehall@gmail.com> | <gzxuchao@163.com>
// +----------------------------------------------------------------------
// | Description: ORM 原生 SQL 查询(CTE / UNION)
// +----------------------------------------------------------------------

package orm

import (
	"context"
	"fmt"
	"reflect"
	"strings"
)

// Raw 执行原生 SELECT, 用于 CTE / UNION / 复杂查询
// 结果按模型字段映射, 不应用软删除过滤与预加载
func (r *Repository[T]) Raw(ctx context.Context, query string, args ...any) ([]T, error) {
	values, err := r.rawValues(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	list := make([]T, 0, len(values))
	for _, value := range values {
		item, ok := value.Interface().(T)
		if !ok {
			return nil, fmt.Errorf("orm: raw scan type mismatch")
		}
		list = append(list, item)
	}
	return list, nil
}

// RawOne 执行原生 SELECT 并返回第一条
func (r *Repository[T]) RawOne(ctx context.Context, query string, args ...any) (*T, error) {
	list, err := r.Raw(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	if len(list) == 0 {
		return nil, ErrNotFound
	}
	return &list[0], nil
}

func (r *Repository[T]) rawValues(ctx context.Context, query string, args ...any) ([]reflect.Value, error) {
	query = strings.TrimSpace(strings.TrimSuffix(strings.TrimSpace(query), ";"))
	lower := strings.ToLower(query)
	if !strings.HasPrefix(lower, "select") && !strings.HasPrefix(lower, "with") {
		return nil, fmt.Errorf("orm: raw query must be SELECT or WITH")
	}
	db, release := r.connection()
	defer release()

	sqlCtx := context.Background()
	if ctx != nil {
		sqlCtx = ctx
	}
	rows, err := db.DB().QueryContext(sqlCtx, query, args...)
	if err != nil {
		return nil, err
	}
	return scanRowsReflect(rows, r.meta, r.meta.typ)
}
