// +----------------------------------------------------------------------
// | darkerjoe [ TheNightGaveMeBlackEyes,ButIUseThemToSearchForLight ]
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Author: darkerjoe <xujoehall@gmail.com> | <gzxuchao@163.com>
// +----------------------------------------------------------------------
// | Description: EventStore 事件存储接口
// +----------------------------------------------------------------------
package ddd

type EventStore interface {
	// Append 领域事件追加存储.
	Append(event Event)
	// AllEventStoreSince 领域事件查找.
	AllEventStoreSince(id string) Event
}
