// +----------------------------------------------------------------------
// | darkerjoe [ TheNightGaveMeBlackEyes,ButIUseThemToSearchForLight ]
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Author: darkerjoe <xujoehall@gmail.com> | <gzxuchao@163.com>
// +----------------------------------------------------------------------
// | Description: buildExpired 生成过期时间
// +----------------------------------------------------------------------
package cache

import (
	"fmt"
	"time"
)

// 生成过期时间
func buildExpired(ttl int) time.Time {
	// 当 ttl=0 时, 代表 "永不过期", 使用零值表示
	if ttl == 0 {
		return time.Time{}
	}
	nowTime := time.Now()
	duration, _ := time.ParseDuration(fmt.Sprintf("%ds", ttl))
	return nowTime.Add(duration)
}
