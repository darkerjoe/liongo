// +----------------------------------------------------------------------
// | darkerjoe [ TheNightGaveMeBlackEyes,ButIUseThemToSearchForLight ]
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Author: darkerjoe <xujoehall@gmail.com> | <gzxuchao@163.com>
// +----------------------------------------------------------------------
// | Description: Domain aggregate repository port
// +----------------------------------------------------------------------
package repository

import (
	"context"

	"github.com/darkerjoe/liongo/core"
	"github.com/darkerjoe/liongo/ddd/domain/model"
)

// Repository is the domain-facing aggregate persistence port. The concrete
// implementation, including transaction and event-stream integration, belongs
// to the infrastructure layer.
type Repository interface {
	ById(id string, entityModel model.EntityModel) (model.Entity, error)
	Search(condition []core.DbCondition, entityModel model.EntityModel) ([]model.Entity, error)
	SaveAggregate(ctx context.Context, entity model.Entity) error
}
