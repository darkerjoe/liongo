// +----------------------------------------------------------------------
// | darkerjoe [ TheNightGaveMeBlackEyes,ButIUseThemToSearchForLight ]
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Author: darkerjoe <xujoehall@gmail.com> | <gzxuchao@163.com>
// +----------------------------------------------------------------------
// | Description: 源代码：dev/examples/authz-task/infra/repository.go
// +----------------------------------------------------------------------

package infra

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/darkerjoe/liongo/v8/core"
	"github.com/darkerjoe/liongo/v8/dev/examples/authz-task/domain"
)

type Repository struct {
	db    core.Db
	table string
}

func NewRepository(db core.Db, table string) (*Repository, error) {
	if db == nil {
		return nil, errors.New("authz example: db is nil")
	}
	if table == "" {
		table = "authz_demo_tasks"
	}
	return &Repository{db: db, table: table}, nil
}

var _ domain.Repository = (*Repository)(nil)

// Find 在授权 scope 内查询；缺 tenant 直接失败关闭。
func (r *Repository) Find(ctx context.Context, scope core.AccessScope, id string) (*domain.Task, error) {
	if scope.TenantID == "" {
		return nil, fmt.Errorf("%w: repository requires tenant scope", core.ErrTenantRequired)
	}
	var task domain.Task
	err := r.db.DB().QueryRowContext(ctx, fmt.Sprintf(
		`SELECT id,tenant_id,owner_id,title,secret FROM %s WHERE id=? AND tenant_id=?`,
		r.table), id, scope.TenantID).Scan(&task.ID, &task.TenantID, &task.OwnerID, &task.Title, &task.Secret)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, core.ErrNotExist
	}
	if err != nil {
		return nil, err
	}
	return &task, nil
}
