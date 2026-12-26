// +----------------------------------------------------------------------
// | darkerjoe [ TheNightGaveMeBlackEyes,ButIUseThemToSearchForLight ]
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Author: darkerjoe <xujoehall@gmail.com> | <gzxuchao@163.com>
// +----------------------------------------------------------------------
// | Description: Read-side DAO contracts
// +----------------------------------------------------------------------
package dao

import (
	"context"
	"errors"

	"github.com/darkerjoe/liongo/ddd/application/dto"
)

// ErrNotFound means a read model row does not exist.
var ErrNotFound = errors.New("dao: not found")

// Sort describes one read-side ordering instruction.
type Sort struct {
	Field string
	Desc  bool
}

// Query is the read-side filter contract. It must not mutate state.
type Query struct {
	Filters map[string]any
	Page    dto.PageRequest
	Sort    []Sort
}

// ReadDAO is a table/read-model data access contract. Aggregate writes must use
// the DDD Repository instead so invariants, optimistic locks and event
// publication are preserved.
type ReadDAO[T any] interface {
	Find(ctx context.Context, id string) (T, error)
	List(ctx context.Context, query Query) (dto.PageResult[T], error)
}
