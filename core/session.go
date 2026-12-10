// +----------------------------------------------------------------------
// | darkerjoe [ TheNightGaveMeBlackEyes,ButIUseThemToSearchForLight ]
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Author: darkerjoe <xujoehall@gmail.com> | <gzxuchao@163.com>
// +----------------------------------------------------------------------
// | Description: Session session接口
// +----------------------------------------------------------------------
package core

import (
	"fmt"

	"github.com/darkerjoe/liongo/apientry"
)

// Session 会话接口
// 有状态方案: Cookie 只保存签名后的会话 ID, 数据存服务端
type Session interface {
	// Id 返回会话 ID
	Id() string
	// Get 读取会话值
	Get(key string) (any, bool)
	// Set 写入会话值
	Set(key string, val any)
	// Del 删除会话值
	Del(key string)
	// Clear 清空会话值
	Clear()
	// Regenerate 重新生成会话 ID(登录成功后必须调用, 防会话固定)
	Regenerate() error
	// Save 持久化并下发 Cookie
	Save() error
	// Destroy 销毁会话(删除服务端数据并过期 Cookie)
	Destroy() error
}

// SessionFactory 工厂函数类型: Session 是每请求组件
type SessionFactory func(req apientry.Request, config map[string]any) (Session, error)

// sessionStore 组件注册存储
var sessionStore = make(map[string]SessionFactory)

// RegisterSession 注册 Session 组件
func RegisterSession(name string, factory SessionFactory) {
	if _, exists := sessionStore[name]; exists {
		panic(fmt.Sprintf("the Session component %s already registered", name))
	}
	sessionStore[name] = factory
}

// NewSession 选择 Session 组件并实例化
func NewSession(name string, req apientry.Request, config map[string]any) (Session, error) {
	if fn, ok := sessionStore[name]; ok {
		return fn(req, config)
	}
	return nil, fmt.Errorf("the Session component %s not found", name)
}
