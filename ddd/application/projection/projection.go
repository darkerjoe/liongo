// +----------------------------------------------------------------------
// | darkerjoe [ TheNightGaveMeBlackEyes,ButIUseThemToSearchForLight ]
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Author: darkerjoe <xujoehall@gmail.com> | <gzxuchao@163.com>
// +----------------------------------------------------------------------
// | Description: Application projection and read-model rebuild contracts
// +----------------------------------------------------------------------
package projection

import (
	"context"

	"github.com/darkerjoe/liongo/core"
	"github.com/darkerjoe/liongo/ddd/domain/event"
)

// Projection applies one durable event to a read model. Apply must be
// idempotent and must use tx for all database writes.
type Projection interface {
	Name() string
	Apply(ctx context.Context, tx core.Db, record event.Record) error
}

// Rebuilder is an optional Projection capability. Clear must remove only this
// projection's read model and must be idempotent.
type Rebuilder interface {
	Clear(ctx context.Context, tx core.Db) error
}
