// +----------------------------------------------------------------------
// | darkerjoe [ TheNightGaveMeBlackEyes,ButIUseThemToSearchForLight ]
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Author: darkerjoe <xujoehall@gmail.com> | <gzxuchao@163.com>
// +----------------------------------------------------------------------
// | Description: EntityId 领域实体唯一标识接口
// +----------------------------------------------------------------------
package model

import (
	"github.com/darkerjoe/liongo/v8/internal/x/tools"
)

type EntityId interface {
	// 返回领域实体标识字符串
	// 字符串为 16 byte(128 bit)，共36个字符长度
	// 格式像这样：xxxxxxxx-xxxx-xxxx-xxxx-xxxxxxxxxxxx
	GetId() string
	// 比较两个EntityId 是否相同
	// 相同返回true，否则返回false
	Equal(oei EntityId) bool
}
type EntityIdFactory struct {
	id string
}

// 静态函数
func EntityIdStatic(id string) (EntityId, bool) {
	if id != "" {
		if err := tools.CheckUid(id); err == nil {
			return &EntityIdFactory{id: id}, true
		}
		return nil, false
	}
	newUid, err := tools.BuildUid(7)
	if err != nil {
		return nil, false
	}
	return &EntityIdFactory{id: newUid}, true
}

// 返回领域实体标识字符串
// 字符串为 16 byte(128 bit)，共36个字符长度
// 格式像这样：xxxxxxxx-xxxx-xxxx-xxxx-xxxxxxxxxxxx
func (eif *EntityIdFactory) GetId() string {
	return eif.id
}

// 比较两个EntityId 是否相同
// 相同返回true，否则返回false
func (eif *EntityIdFactory) Equal(oei EntityId) bool {
	return eif.GetId() == oei.GetId()
}
