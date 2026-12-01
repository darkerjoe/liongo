// +----------------------------------------------------------------------
// | darkerjoe [ TheNightGaveMeBlackEyes,ButIUseThemToSearchForLight ]
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Author: darkerjoe <xujoehall@gmail.com> | <gzxuchao@163.com>
// +----------------------------------------------------------------------
// | Description: Subscriber 事件订阅器接口, 事件接收者
// +----------------------------------------------------------------------
package core

type Subscriber interface {
	// IsSubscribedTo 返回对某事件是否感兴趣
	InterestedTo() bool
	// 领域事件订阅器入口
	Handler(event Event) error
}
