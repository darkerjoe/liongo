// +----------------------------------------------------------------------
// | darkerjoe [ TheNightGaveMeBlackEyes,ButIUseThemToSearchForLight ]
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Author: darkerjoe <xujoehall@gmail.com> | <gzxuchao@163.com>
// +----------------------------------------------------------------------
// | Description: ORM 链式查询(AND/OR 分组 + 子查询)
// +----------------------------------------------------------------------

package orm

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/darkerjoe/liongo/v8/core"
)

// ErrNotFound 查询不到记录
var ErrNotFound = errors.New("orm: record not found")

// Page 分页结果
type Page[T any] struct {
	List  []T
	Total int64
	Page  int
	Size  int
	Pages int
}

// Query 链式查询, 非并发安全; 需要在多 goroutine 间共享时请各自创建
type Query[T any] struct {
	repo        *Repository[T]
	groups      [][]conditionSpec
	orderColumn string
	orderDir    string
	fields      string
	limit       int
	offset      int
	page        int
	size        int
	with        []string
	unscoped    bool
}

// Query 创建查询
func (r *Repository[T]) Query() *Query[T] {
	return &Query[T]{repo: r}
}

// Where 等值条件(AND)
func (q *Query[T]) Where(column string, value any) *Query[T] {
	q.addCondition(conditionSpec{column: column, op: "eq", values: []any{value}}, false)
	return q
}

// WhereOp 指定操作符(AND): eq/ne/lt/lte/gt/gte/in/like/left_like/right_like
func (q *Query[T]) WhereOp(column, op string, value any) *Query[T] {
	q.addCondition(conditionSpec{column: column, op: normalizeOp(op), values: []any{value}}, false)
	return q
}

// WhereIn IN 条件(AND)
func (q *Query[T]) WhereIn(column string, values ...any) *Query[T] {
	q.addCondition(conditionSpec{column: column, op: "in", values: values}, false)
	return q
}

// WhereInRaw IN (子查询) 条件(AND)
func (q *Query[T]) WhereInRaw(column, subquery string, args ...any) *Query[T] {
	q.addCondition(conditionSpec{column: column, op: "in_raw", subquery: subquery, values: args}, false)
	return q
}

// OrWhere 开启新的 OR 分组, 组内仍是 AND
func (q *Query[T]) OrWhere(column string, value any) *Query[T] {
	q.addCondition(conditionSpec{column: column, op: "eq", values: []any{value}}, true)
	return q
}

// OrWhereOp 开启新的 OR 分组并指定操作符
func (q *Query[T]) OrWhereOp(column, op string, value any) *Query[T] {
	q.addCondition(conditionSpec{column: column, op: normalizeOp(op), values: []any{value}}, true)
	return q
}

// OrWhereIn 开启新的 OR 分组 IN 条件
func (q *Query[T]) OrWhereIn(column string, values ...any) *Query[T] {
	q.addCondition(conditionSpec{column: column, op: "in", values: values}, true)
	return q
}

// OrWhereInRaw 开启新的 OR 分组 IN (子查询)
func (q *Query[T]) OrWhereInRaw(column, subquery string, args ...any) *Query[T] {
	q.addCondition(conditionSpec{column: column, op: "in_raw", subquery: subquery, values: args}, true)
	return q
}

func (q *Query[T]) addCondition(spec conditionSpec, newGroup bool) {
	if len(q.groups) == 0 {
		q.groups = [][]conditionSpec{{}}
	}
	if newGroup {
		q.groups = append(q.groups, []conditionSpec{spec})
		return
	}
	last := len(q.groups) - 1
	q.groups[last] = append(q.groups[last], spec)
}

// Order 排序, direction 为 ASC/DESC
func (q *Query[T]) Order(column, direction string) *Query[T] {
	q.orderColumn = column
	q.orderDir = direction
	return q
}

// Select 指定查询列, 默认 *
func (q *Query[T]) Select(columns ...string) *Query[T] {
	q.fields = strings.Join(columns, ",")
	return q
}

// With 预加载关系, 支持点号嵌套: With("User.Profile")
func (q *Query[T]) With(names ...string) *Query[T] {
	q.with = append(q.with, names...)
	return q
}

// Unscoped 包含软删除记录
func (q *Query[T]) Unscoped() *Query[T] {
	q.unscoped = true
	return q
}

// Limit 限制条数
func (q *Query[T]) Limit(limit int) *Query[T] {
	q.limit = limit
	return q
}

// Offset 跳过条数
func (q *Query[T]) Offset(offset int) *Query[T] {
	q.offset = offset
	return q
}

// Page 设置分页参数
func (q *Query[T]) Page(page, size int) *Query[T] {
	if page <= 0 {
		page = 1
	}
	if size <= 0 {
		size = 20
	}
	q.page = page
	q.size = size
	q.limit = size
	q.offset = (page - 1) * size
	return q
}

// All 查询全部
func (q *Query[T]) All(ctx context.Context) ([]T, error) {
	db, release := q.repo.connection()
	defer release()
	return q.all(ctx, db)
}

// First 查询第一条
func (q *Query[T]) First(ctx context.Context) (*T, error) {
	clone := q.clone()
	clone.limit = 1
	clone.offset = 0
	list, err := clone.All(ctx)
	if err != nil {
		return nil, err
	}
	if len(list) == 0 {
		return nil, ErrNotFound
	}
	return &list[0], nil
}

// Count 统计总数
func (q *Query[T]) Count(ctx context.Context) (int64, error) {
	db, release := q.repo.connection()
	defer release()
	return q.count(ctx, db)
}

// Paginate 执行分页查询
func (q *Query[T]) Paginate(ctx context.Context) (*Page[T], error) {
	db, release := q.repo.connection()
	defer release()

	total, err := q.count(ctx, db)
	if err != nil {
		return nil, err
	}
	list, err := q.all(ctx, db)
	if err != nil {
		return nil, err
	}
	size := q.size
	if size <= 0 {
		size = 20
	}
	page := q.page
	if page <= 0 {
		page = 1
	}
	pages := int((total + int64(size) - 1) / int64(size))
	return &Page[T]{List: list, Total: total, Page: page, Size: size, Pages: pages}, nil
}

func (q *Query[T]) clone() *Query[T] {
	clone := *q
	clone.groups = make([][]conditionSpec, len(q.groups))
	for i, group := range q.groups {
		clone.groups[i] = append([]conditionSpec(nil), group...)
	}
	clone.with = append([]string(nil), q.with...)
	return &clone
}

func (q *Query[T]) all(ctx context.Context, base core.Db) ([]T, error) {
	db, err := q.build(ctx, base)
	if err != nil {
		return nil, err
	}
	rows, err := db.Select()
	if err != nil {
		return nil, err
	}
	list, err := scanRows[T](rows, q.repo.meta)
	if err != nil {
		return nil, err
	}
	if err := q.preload(ctx, base, list); err != nil {
		return nil, err
	}
	return list, nil
}

func (q *Query[T]) count(ctx context.Context, base core.Db) (int64, error) {
	db, err := q.build(ctx, base)
	if err != nil {
		return 0, err
	}
	return db.Count()
}

// build 生成一次性的 Db 链
func (q *Query[T]) build(ctx context.Context, base core.Db) (core.Db, error) {
	equalities := make(map[string]any)
	conditions := make([]core.DbCondition, 0)

	if q.repo.meta.soft != nil && !q.unscoped {
		conditions = append(conditions, nullCondition{column: q.repo.meta.soft.column})
	}

	switch {
	case len(q.groups) == 0:
		// 无条件
	case len(q.groups) == 1:
		for _, spec := range q.groups[0] {
			if spec.op == "eq" {
				field, ok := q.repo.meta.byColumn[spec.column]
				if !ok {
					return nil, fmt.Errorf("orm: unknown column %q", spec.column)
				}
				equalities[field.column] = spec.values[0]
				continue
			}
			condition, err := q.specCondition(spec)
			if err != nil {
				return nil, err
			}
			conditions = append(conditions, condition)
		}
	default:
		groups := make([][]core.DbCondition, 0, len(q.groups))
		for _, group := range q.groups {
			parts := make([]core.DbCondition, 0, len(group))
			for _, spec := range group {
				condition, err := q.specCondition(spec)
				if err != nil {
					return nil, err
				}
				parts = append(parts, condition)
			}
			groups = append(groups, parts)
		}
		conditions = append(conditions, orGroupCondition{groups: groups})
	}

	fields := q.fields
	if fields == "" {
		fields = "*"
	} else {
		for _, column := range strings.Split(fields, ",") {
			if _, ok := q.repo.meta.byColumn[strings.TrimSpace(column)]; !ok {
				return nil, fmt.Errorf("orm: unknown select column %q", column)
			}
		}
	}

	db := base.Table(q.repo.table)
	if ctx != nil {
		db = db.SetContext(ctx)
	}
	db = db.Field(fields)
	if len(equalities) > 0 {
		db = db.Where(equalities)
	}
	if len(conditions) > 0 {
		db = db.Condition(conditions)
	}
	if q.orderColumn != "" {
		if _, ok := q.repo.meta.byColumn[q.orderColumn]; !ok {
			return nil, fmt.Errorf("orm: unknown order column %q", q.orderColumn)
		}
		direction := strings.ToUpper(strings.TrimSpace(q.orderDir))
		if direction != "ASC" && direction != "DESC" {
			return nil, fmt.Errorf("orm: order direction must be ASC or DESC")
		}
		db = db.Order(map[string]string{q.orderColumn: direction}, false)
	}
	if q.limit > 0 {
		db = db.Limit(q.limit)
	}
	if q.offset > 0 {
		db = db.Offset(q.offset)
	}
	return db, nil
}

// specCondition 把单个条件转换为 DbCondition
func (q *Query[T]) specCondition(spec conditionSpec) (core.DbCondition, error) {
	if _, ok := q.repo.meta.byColumn[spec.column]; !ok {
		return nil, fmt.Errorf("orm: unknown column %q", spec.column)
	}
	switch spec.op {
	case "eq":
		return equalityCondition{column: spec.column, value: spec.values[0]}, nil
	case "in_raw":
		subquery := strings.TrimSpace(strings.TrimSuffix(strings.TrimSpace(spec.subquery), ";"))
		if subquery == "" || !strings.HasPrefix(strings.ToLower(subquery), "select") {
			return nil, fmt.Errorf("orm: subquery must be a SELECT statement")
		}
		return subqueryCondition{column: spec.column, subquery: subquery, args: spec.values}, nil
	}
	if !allowedOps[spec.op] {
		return nil, fmt.Errorf("orm: unsupported operator %q", spec.op)
	}
	return buildConditionFor(q.repo.meta, spec)
}
