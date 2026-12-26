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
package event

type Store interface {
	// Append 领域事件追加存储.
	Append(event Event)
	// AllEventStoreSince 领域事件查找.
	AllStoreSince(id string) Event
}
