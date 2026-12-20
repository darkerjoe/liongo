// +----------------------------------------------------------------------
// | darkerjoe [ TheNightGaveMeBlackEyes,ButIUseThemToSearchForLight ]
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Author: darkerjoe <xujoehall@gmail.com> | <gzxuchao@163.com>
// +----------------------------------------------------------------------
// | Description: 源代码：dev/examples/authz-task/domain/task.go
// +----------------------------------------------------------------------

package domain

import (
	"context"

	"github.com/darkerjoe/liongo/v8/core"
)

// Task 是权限示例的领域对象。
type Task struct {
	ID       string
	TenantID string
	OwnerID  string
	Title    string
	Secret   string
}

// Repository 必须接收 AccessScope，禁止无 scope 查询。
type Repository interface {
	Find(ctx context.Context, scope core.AccessScope, id string) (*Task, error)
}
