// +----------------------------------------------------------------------
// | darkerjoe [ TheNightGaveMeBlackEyes,ButIUseThemToSearchForLight ]
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Author: darkerjoe <xujoehall@gmail.com> | <gzxuchao@163.com>
// +----------------------------------------------------------------------
// | Description: SQL Server query placeholder rebinding
// +----------------------------------------------------------------------
package projection

import "github.com/darkerjoe/liongo/dbkit"

func sqlServerQuery(query string) (string, error) {
	return dbkit.Rebind(query, dbkit.SQLServerDialect{})
}
