// +----------------------------------------------------------------------
// | darkerjoe [ TheNightGaveMeBlackEyes,ButIUseThemToSearchForLight ]
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Author: darkerjoe <xujoehall@gmail.com> | <gzxuchao@163.com>
// +----------------------------------------------------------------------
// | Description: checkExpired 检查是否过期
// +----------------------------------------------------------------------
package cache

import "time"

// 检查是否过期
// 零值表示永不过期, 返回 false
// 返回 true 表示已过期
func checkExpired(expire time.Time) bool {
	if expire.IsZero() {
		return false
	}
	return expire.Before(time.Now())
}
