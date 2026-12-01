// +----------------------------------------------------------------------
// | darkerjoe [ TheNightGaveMeBlackEyes,ButIUseThemToSearchForLight ]
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Author: darkerjoe <xujoehall@gmail.com> | <gzxuchao@163.com>
// +----------------------------------------------------------------------
// | Description: subclass 子类
// +----------------------------------------------------------------------
package logger

import "bytes"

type subclass struct {
	// abWrite 由父类缓冲刷新时调用, 负责真正写盘/发送
	abWrite func(rb bytes.Buffer) error
	// flush 供 Close 等场景强制刷新
	flush func() error
}
