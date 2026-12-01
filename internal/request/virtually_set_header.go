// +----------------------------------------------------------------------
// | darkerjoe [ TheNightGaveMeBlackEyes,ButIUseThemToSearchForLight ]
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Author: darkerjoe <xujoehall@gmail.com> | <gzxuchao@163.com>
// +----------------------------------------------------------------------
// | Description: VirtuallySetHeader 模拟命令行模式 header 参数
// |              模拟可添加(http.Header.Set)的http.Header的类型, 如Content-Type等
// |              传参格式为: name1:value;name2:value;...
// |              参数实现 flag.Value 接口
// +----------------------------------------------------------------------
package request

import "strings"

// 模拟可设置(Set)的http.Header的类型, 如Content-Type等
// 传参格式为: name1:value;name2:value;...
type VirtuallySetHeader map[string]string

// 实现 flag.Value 的 Set 方法
func (vh *VirtuallySetHeader) Set(val string) error {
	format := make(map[string]string)
	parts := strings.SplitSeq(val, ";")
	for part := range parts {
		kv := strings.SplitN(part, ":", 2)
		if len(kv) != 2 {
			continue // 忽略掉不合法的条目
		}
		key := strings.TrimSpace(kv[0])
		format[key] = strings.TrimSpace(kv[1])
	}
	*vh = format
	return nil
}

// 实现 flag.Value 的 String 方法
func (vh *VirtuallySetHeader) String() string {
	var str string
	for key, val := range *vh {
		str = str + key + ":" + val + ";"
	}
	return strings.TrimRight(str, ";")
}
