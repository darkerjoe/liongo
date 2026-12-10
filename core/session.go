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
