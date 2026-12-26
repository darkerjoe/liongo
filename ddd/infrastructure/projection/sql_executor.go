// +----------------------------------------------------------------------
// | darkerjoe [ TheNightGaveMeBlackEyes,ButIUseThemToSearchForLight ]
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Author: darkerjoe <xujoehall@gmail.com> | <gzxuchao@163.com>
// +----------------------------------------------------------------------
// | Description: Shared SQL executor lookup for projection stores
// +----------------------------------------------------------------------
package projection

import (
	"fmt"

	"github.com/darkerjoe/liongo/core"
	"github.com/darkerjoe/liongo/internal/x/sqlx"
)

func sqlExecutor(db core.Db) (sqlx.Executor, error) {
	exec, ok := sqlx.ExecutorFor(db)
	if !ok {
		return nil, fmt.Errorf("projection: db driver does not support transaction-aware SQL")
	}
	return exec, nil
}
